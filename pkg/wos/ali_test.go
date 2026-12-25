package wos

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

// newTestAliService 构造测试用阿里云OSS服务, SignURL为本地计算, 不需要真实凭证和网络
func newTestAliService(t *testing.T, cfg *WxOssConfig) WxObjectStorageService {
	t.Helper()
	srv, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New ali service fail: %v", err)
	}
	return srv
}

func TestNormalizeAliEndpoint(t *testing.T) {
	cases := []struct {
		endpoint string
		useSSL   bool
		want     string
	}{
		{"oss-cn-hangzhou.aliyuncs.com", true, "https://oss-cn-hangzhou.aliyuncs.com"},
		{"oss-cn-hangzhou.aliyuncs.com", false, "http://oss-cn-hangzhou.aliyuncs.com"},
		{"https://oss-cn-hangzhou.aliyuncs.com", false, "https://oss-cn-hangzhou.aliyuncs.com"},
		{" http://oss-cn-hangzhou-internal.aliyuncs.com ", true, "http://oss-cn-hangzhou-internal.aliyuncs.com"},
	}
	for _, c := range cases {
		if got := normalizeAliEndpoint(c.endpoint, c.useSSL); got != c.want {
			t.Errorf("normalizeAliEndpoint(%q, %v) = %q, want %q", c.endpoint, c.useSSL, got, c.want)
		}
	}
}

func TestNewWithAliProvider(t *testing.T) {
	srv := newTestAliService(t, &WxOssConfig{
		Provider:   Ali,
		Endpoint:   "oss-cn-hangzhou.aliyuncs.com",
		AccessKey:  "test-ak",
		SecretKey:  "test-sk",
		BucketName: "test-bucket",
		UseSSL:     true,
	})
	if _, ok := srv.(*wxObjectStorageService).uploaderDownloader.(signer); !ok {
		t.Fatal("ali service should implement signer")
	}

	if _, err := New(&WxOssConfig{Provider: "unknown"}, nil); err != InvalidProvider {
		t.Fatalf("expect InvalidProvider, got %v", err)
	}
}

func TestAliPreSignUpload(t *testing.T) {
	srv := newTestAliService(t, &WxOssConfig{
		Provider:   Ali,
		Endpoint:   "oss-cn-hangzhou-internal.aliyuncs.com",
		SignEndpoint: "oss-cn-hangzhou.aliyuncs.com",
		AccessKey:  "test-ak",
		SecretKey:  "test-sk",
		BucketName: "test-bucket",
		UseSSL:     true,
	})

	res, err := srv.PreSignUpload(context.Background(), &SignUploadReq{
		ModuleName:  "mod",
		FuncName:    "fn",
		StorageType: StorageTypePermanent,
		FileName:    "测试.pdf",
	})
	if err != nil {
		t.Fatalf("PreSignUpload fail: %v", err)
	}
	if res.Provider != Ali {
		t.Errorf("provider = %q, want ali", res.Provider)
	}
	//未配置过期时间时使用默认2分钟(数值120, 单位秒)
	if res.ExpireTime != int64(DefaultPreSignExpiry) {
		t.Errorf("expire = %d, want %d", res.ExpireTime, int64(DefaultPreSignExpiry))
	}
	u, err := url.Parse(res.SignURL)
	if err != nil {
		t.Fatalf("parse sign url fail: %v", err)
	}
	//签名URL必须使用外部可访问的SignEndpoint, 而不是internal endpoint
	if u.Host != "test-bucket.oss-cn-hangzhou.aliyuncs.com" {
		t.Errorf("host = %q, want test-bucket.oss-cn-hangzhou.aliyuncs.com", u.Host)
	}
	if u.Query().Get("Signature") == "" || u.Query().Get("Expires") == "" {
		t.Errorf("sign url missing signature params: %s", res.SignURL)
	}
	if res.Headers["Content-Type"] != "application/pdf" {
		t.Errorf("content-type = %q, want application/pdf", res.Headers["Content-Type"])
	}
}

func TestAliPreSignDownload(t *testing.T) {
	srv := newTestAliService(t, &WxOssConfig{
		Provider:     Ali,
		Endpoint:     "oss-cn-hangzhou.aliyuncs.com",
		AccessKey:    "test-ak",
		SecretKey:    "test-sk",
		BucketName:   "test-bucket",
		UseSSL:       true,
		PublicAccess: []string{"perm/public/"},
	})

	objectKey := "perm/mod/fn/0d98b6b9-0cd2-4231-a18a-66f5c66bdc45-报告.pdf"

	//下载模式: 携带response-content-disposition指定下载文件名
	res, err := srv.PreSignDownload(context.Background(), &SignDownloadReq{ObjectKey: objectKey})
	if err != nil {
		t.Fatalf("PreSignDownload fail: %v", err)
	}
	if res.Provider != Ali || res.ObjectKey != objectKey {
		t.Errorf("unexpected resp: %+v", res)
	}
	u, err := url.Parse(res.SignUrl)
	if err != nil {
		t.Fatalf("parse sign url fail: %v", err)
	}
	disposition := u.Query().Get("response-content-disposition")
	if !strings.HasPrefix(disposition, "attachment;filename=") {
		t.Errorf("disposition = %q, want attachment", disposition)
	}
	//未指定文件名时从objectKey中剥离uuid前缀
	if !strings.Contains(disposition, url.PathEscape("报告.pdf")) {
		t.Errorf("disposition = %q, want extracted file name", disposition)
	}

	//预览模式: 不设置content-disposition, 浏览器按Content-Type内联展示
	res, err = srv.PreSignDownload(context.Background(), &SignDownloadReq{ObjectKey: objectKey, Preview: true})
	if err != nil {
		t.Fatalf("PreSignDownload preview fail: %v", err)
	}
	if strings.Contains(res.SignUrl, "response-content-disposition") {
		t.Errorf("preview url should not contain content-disposition: %s", res.SignUrl)
	}

	//公开前缀命中: 返回未签名的公开访问URL
	res, err = srv.PreSignDownload(context.Background(), &SignDownloadReq{ObjectKey: "perm/public/logo.png"})
	if err != nil {
		t.Fatalf("PreSignDownload anonymous fail: %v", err)
	}
	if strings.Contains(res.SignUrl, "Signature=") {
		t.Errorf("anonymous url should be unsigned: %s", res.SignUrl)
	}
	if res.SignUrl != "https://test-bucket.oss-cn-hangzhou.aliyuncs.com/perm/public/logo.png" {
		t.Errorf("anonymous url = %s", res.SignUrl)
	}
}

func TestAliPublicURL(t *testing.T) {
	a := &aliObjectStorageService{signScheme: "https", signHost: "oss-cn-hangzhou.aliyuncs.com"}
	got := a.publicURL("bkt", "perm/目录/a b.png")
	want := "https://bkt.oss-cn-hangzhou.aliyuncs.com/perm/%E7%9B%AE%E5%BD%95/a%20b.png"
	if got != want {
		t.Errorf("publicURL = %q, want %q", got, want)
	}

	//CNAME自定义域名已绑定bucket, 不再拼接bucket前缀
	a = &aliObjectStorageService{signScheme: "https", signHost: "file.example.com", signCname: true}
	got = a.publicURL("bkt", "perm/a.png")
	want = "https://file.example.com/perm/a.png"
	if got != want {
		t.Errorf("cname publicURL = %q, want %q", got, want)
	}
}