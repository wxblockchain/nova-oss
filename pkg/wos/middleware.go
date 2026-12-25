package wos

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
)

// ShouldSkipAuth 是否跳过中间件
func ShouldSkipAuth(c *gin.Context) bool {

	p := c.FullPath()
	//上传接口 不支持跳过
	if p == SignUploadPath {
		return false
	}

	if p == SignDownloadPath {
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			return false
		}
		// 还原 body，供后续 handler 使用
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		var reqs []DownloadSignReq
		if err = json.NewDecoder(bytes.NewBuffer(bodyBytes)).Decode(&reqs); err != nil {
			return false
		}
		for _, req := range reqs {
			//含有非公开key时必须鉴权, 防止混入公开key绕过token校验
			if !isAnonymous(c, req.ObjectKey) {
				return false
			}
		}
		//全部为公开key, 允许匿名获取下载签名
		return true
	}

	return false
}

func isAnonymous(c *gin.Context, objectKey string) bool {
	for _, p := range ossConfig.PublicAccess {
		if strings.HasPrefix(objectKey, p) {
			return true
		}
	}
	return false
}
