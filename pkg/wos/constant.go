package wos

import "time"

const (
	//DefaultPreSignExpiry 默认签名有效时长, 数值单位为秒(2分钟), 配置和请求均未指定时使用
	DefaultPreSignExpiry time.Duration = 120
)

const (
	//UploadPath 默认上传路径
	UploadPath string = "/api/v1/common/file/upload"
	//DownloadPath 默认下载路径
	DownloadPath string = "/api/v1/common/file/download"

	//SignUploadPath 生成上传签名
	SignUploadPath string = "/api/v1/common/file/generate-upload-sign-url"
	//SignDownloadPath 生成下载签名
	SignDownloadPath string = "/api/v1/common/file/generate-sign-download-url"
)
