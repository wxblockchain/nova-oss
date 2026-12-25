// Copyright 2017 The Wx. All rights reserved.
// Package wos implements access to oss(minio/s3/ali oss/other)

package wos

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// aliObjectStorageService 阿里云OSS存储实现
// 实现 uploaderDownloader(上传/下载) 和 signer(直传预签名) 两个接口,
// 与 minioObjectStorageService 对等, 由 New 根据 provider=ali 创建
type aliObjectStorageService struct {
	client     *oss.Client //数据读写客户端, 使用内部Endpoint(如k8s/内网场景配置internal endpoint)
	signClient *oss.Client //预签名客户端, 使用外部可访问的SignEndpoint, 保证生成的URL前端可以直接访问
	bucket     string      //全局默认bucket, 请求未指定bucket时使用

	signScheme string //签名endpoint的协议(http/https), 用于拼接匿名访问URL
	signHost   string //签名endpoint的host(不含协议), 用于拼接匿名访问URL
	signCname  bool   //签名endpoint是否为自定义域名(CNAME绑定到bucket), 影响URL拼接方式
}

// newAliObjectStorageService 创建阿里云OSS存储服务
// 参数:
//
//	cfg - oss配置, Endpoint/AccessKey/SecretKey/BucketName必填;
//	      SignEndpoint用于生成预签名URL, 不配置时复用Endpoint;
//	      Region对阿里云无需配置(region信息由endpoint决定, 如oss-cn-hangzhou.aliyuncs.com)
//
// 返回:
//
//	*aliObjectStorageService - 阿里云OSS存储服务
//	error - 配置非法(如endpoint为空)时返回
func newAliObjectStorageService(cfg *WxOssConfig) (*aliObjectStorageService, error) {
	//数据读写客户端, 走内部endpoint
	client, err := oss.New(normalizeAliEndpoint(cfg.Endpoint, cfg.UseSSL), cfg.AccessKey, cfg.SecretKey)
	if err != nil {
		return nil, err
	}

	//预签名客户端, 走外部可访问的endpoint; 未配置SignEndpoint时复用Endpoint
	signEndpoint := cfg.SignEndpoint
	if strings.TrimSpace(signEndpoint) == "" {
		signEndpoint = cfg.Endpoint
	}
	signEndpoint = normalizeAliEndpoint(signEndpoint, cfg.UseSSL)
	u, err := url.Parse(signEndpoint)
	if err != nil {
		return nil, err
	}

	//非aliyuncs.com官方域名视为自定义域名(CNAME), 需要开启UseCname,
	//否则SDK会自动拼接 bucket.endpoint 形式的三级域名导致URL错误
	cname := !strings.Contains(u.Host, ".aliyuncs.com")
	var opts []oss.ClientOption
	if cname {
		opts = append(opts, oss.UseCname(true))
	}
	signClient, err := oss.New(signEndpoint, cfg.AccessKey, cfg.SecretKey, opts...)
	if err != nil {
		return nil, err
	}

	return &aliObjectStorageService{
		client:     client,
		signClient: signClient,
		bucket:     cfg.BucketName,
		signScheme: u.Scheme,
		signHost:   u.Host,
		signCname:  cname,
	}, nil
}

// normalizeAliEndpoint 规范化阿里云endpoint
// 阿里云SDK要求endpoint带协议前缀, 配置中允许只写host(如oss-cn-hangzhou.aliyuncs.com),
// 此时根据UseSSL补充https/http前缀; 已带协议前缀的配置原样保留
func normalizeAliEndpoint(endpoint string, useSSL bool) string {
	endpoint = strings.TrimSpace(endpoint)
	if strings.Contains(endpoint, "://") {
		return endpoint
	}
	if useSSL {
		return "https://" + endpoint
	}
	return "http://" + endpoint
}

// resolveBucket 解析请求使用的bucket, 请求未指定时取全局配置
func (a *aliObjectStorageService) resolveBucket(bucketName string) string {
	if strings.TrimSpace(bucketName) != "" {
		return bucketName
	}
	return a.bucket
}

// Upload 上传文件
// 参数:
//
//	ctx - 上下文
//	req - 文件上传请求
//	objectKey - oss中的文件key
//	contentType - 文件类型
//
// 返回:
//
//	*FileUploadInfo - 上传结果(ETag取自响应header, FileSize取请求中的文件大小)
//	error - 上传失败返回
func (a *aliObjectStorageService) Upload(ctx context.Context, req *FileUploadReq, objectKey, contentType string) (*FileUploadInfo, error) {
	bucket, err := a.client.Bucket(a.resolveBucket(req.BucketName))
	if err != nil {
		return nil, err
	}

	//用户自定义元数据, SDK会自动添加x-oss-meta-前缀, 与minio实现的UserMetadata对齐
	metadata := map[string]string{
		"upload-time":  fmt.Sprintf("%d", time.Now().Unix()),
		"storage-type": string(req.StorageType),
		"module-name":  req.ModuleName,
		//阿里云要求x-oss-meta-*的值必须是ASCII字符, 中文文件名需要URL编码后存储
		"original-filename": url.QueryEscape(req.FileName),
	}
	for k, v := range req.UploadMetadata {
		metadata[k] = v
	}

	options := []oss.Option{
		oss.WithContext(ctx),
		oss.ContentType(contentType),
	}
	for k, v := range metadata {
		options = append(options, oss.Meta(k, v))
	}

	//PutObject本身不返回ETag, 通过GetResponseHeader捕获响应header获取
	var respHeader http.Header
	options = append(options, oss.GetResponseHeader(&respHeader))

	if err := bucket.PutObject(objectKey, req.FileContent, options...); err != nil {
		return nil, err
	}
	return &FileUploadInfo{
		ObjectKey: objectKey,
		ETag:      strings.Trim(respHeader.Get("ETag"), "\""),
		FileSize:  req.FileSize,
	}, nil
}

// Download 下载文件
//
//	指定文件并下载到本地路径
//
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
//	filePath - 下载文件保存路径
//
// 返回:
//
//	error - 下载失败返回
func (a *aliObjectStorageService) Download(ctx context.Context, req *FileDownloadReq, filePath string) error {
	bucket, err := a.client.Bucket(a.resolveBucket(req.BucketName))
	if err != nil {
		return err
	}
	//SDK内部负责创建/截断目标文件并落盘
	return bucket.GetObjectToFile(req.ObjectKey, filePath, oss.WithContext(ctx))
}

// DownloadAsReader 下载文件
//
//	下载并返回reader, 调用方负责Close
//
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
//
// 返回:
//
//	io.ReadCloser - 文件流
//	error - 下载失败时返回
func (a *aliObjectStorageService) DownloadAsReader(ctx context.Context, req *FileDownloadReq) (io.ReadCloser, error) {
	bucket, err := a.client.Bucket(a.resolveBucket(req.BucketName))
	if err != nil {
		return nil, err
	}
	return bucket.GetObject(req.ObjectKey, oss.WithContext(ctx))
}

// PresignUpload 生成前端直传OSS的预签名上传URL(PUT)
// 参数:
//
//	ctx - 上下文
//	objectKey - oss中的文件key
//	contentType - 文件类型, 前端上传时必须携带相同的Content-Type header, 否则签名校验失败
//	expiry - 签名有效时长, 数值单位为秒(与代理模式的约定一致, 见WxOssConfig.PreSignExpiry)
//
// 返回:
//
//	string - 预签名上传URL
//	error - 签名失败返回
func (a *aliObjectStorageService) PresignUpload(ctx context.Context, objectKey, contentType string, expiry time.Duration) (string, error) {
	bucket, err := a.signClient.Bucket(a.bucket)
	if err != nil {
		return "", err
	}
	//Content-Type参与阿里云URL签名, 必须与前端实际上传的header一致
	return bucket.SignURL(objectKey, oss.HTTPPut, int64(expiry), oss.ContentType(contentType))
}

// PresignDownload 生成前端直连OSS的预签名下载URL(GET)
// 参数:
//
//	ctx - 上下文
//	req - 签名下载请求, 支持指定bucket/下载文件名/预览模式
//	expiry - 签名有效时长, 数值单位为秒
//	anonymous - 是否匿名访问, true时返回未签名的公开访问URL(要求bucket/object为公共读)
//
// 返回:
//
//	string - 预签名下载URL或公开访问URL
//	error - 签名失败返回
func (a *aliObjectStorageService) PresignDownload(ctx context.Context, req *SignDownloadReq, expiry time.Duration, anonymous bool) (string, error) {
	bucketName := a.resolveBucket(req.BucketName)

	//匿名访问: 公开读的对象无需签名, 直接拼接访问URL
	if anonymous {
		return a.publicURL(bucketName, req.ObjectKey), nil
	}

	bucket, err := a.signClient.Bucket(bucketName)
	if err != nil {
		return "", err
	}

	var options []oss.Option
	if !req.Preview {
		//下载模式: 通过response-content-disposition覆盖响应header, 指定下载文件名;
		//预览模式不设置, 浏览器按对象自身的Content-Type内联展示
		fileName := req.FileName
		if strings.TrimSpace(fileName) == "" {
			fileName = ExtractFileName(req.ObjectKey)
		}
		options = append(options, oss.ResponseContentDisposition("attachment;filename="+url.PathEscape(fileName)))
	}
	return bucket.SignURL(req.ObjectKey, oss.HTTPGet, int64(expiry), options...)
}

// publicURL 拼接对象的公开访问URL(匿名访问场景)
// 官方域名使用三级域名形式: scheme://bucket.endpoint/objectKey
// 自定义域名(CNAME)已绑定到bucket, 直接使用: scheme://host/objectKey
func (a *aliObjectStorageService) publicURL(bucketName, objectKey string) string {
	host := a.signHost
	if !a.signCname {
		host = bucketName + "." + host
	}
	//url.URL.String()会对objectKey中的中文/空格等字符做路径转义, 同时保留目录分隔符/
	u := &url.URL{Scheme: a.signScheme, Host: host, Path: "/" + objectKey}
	return u.String()
}