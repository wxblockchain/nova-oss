package wos

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestShouldSkipAuth(t *testing.T) {
	old := ossConfig
	ossConfig = &WxOssConfig{PublicAccess: []string{"perm/public/"}}
	defer func() { ossConfig = old }()

	gin.SetMode(gin.TestMode)
	cases := []struct {
		name string
		reqs []DownloadSignReq
		want bool
	}{
		{"全部公开key可跳过鉴权", []DownloadSignReq{{ObjectKey: "perm/public/a.png"}}, true},
		{"全部私有key必须鉴权", []DownloadSignReq{{ObjectKey: "perm/mod/a.png"}}, false},
		{"混合批次必须鉴权_防止混入公开key绕过", []DownloadSignReq{
			{ObjectKey: "perm/public/a.png"},
			{ObjectKey: "perm/mod/b.png"},
		}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got bool
			var rebound []DownloadSignReq
			r := gin.New()
			r.POST(SignDownloadPath, func(ctx *gin.Context) {
				got = ShouldSkipAuth(ctx)
				//ShouldSkipAuth消费body后必须复原, 后续handler应能正常绑定
				_ = ctx.ShouldBindJSON(&rebound)
			})
			body, _ := json.Marshal(c.reqs)
			req := httptest.NewRequest(http.MethodPost, SignDownloadPath, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(httptest.NewRecorder(), req)

			if got != c.want {
				t.Errorf("ShouldSkipAuth = %v, want %v", got, c.want)
			}
			if len(rebound) != len(c.reqs) {
				t.Errorf("body未复原: rebound %d reqs, want %d", len(rebound), len(c.reqs))
			}
		})
	}
}