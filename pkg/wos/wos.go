// Copyright 2017 The Wx. All rights reserved.
// Package wos implements access to oss(minio/s3/ali oss/other)

package wos

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/china-wanxiang-blockchain/nova-common/logger"
)

type (
	StorageType string
	Provider    string
)

const (
	//StorageTypeTemporary 临时存储
	StorageTypeTemporary StorageType = "temp"
	//StorageTypePermanent 永久存储
	StorageTypePermanent StorageType = "perm"

	MinIo Provider = "minio"
	//Ali 阿里云OSS
	Ali   Provider = "ali"
	Local Provider = "local"
)

// WxOssConfig oss 配置
type WxOssConfig struct {
	Endpoint      string        `mapstructure:"endpoint" json:"endpoint"`               //oss endpoint 内部endpoint，如k8s部署，则配置provider的k8s域名
	SignEndpoint  string        `mapstructure:"sign_endpoint" json:"sign_endpoint"`     //sign endpoint 用于生成签名的endpoint，需要配置外部可以访问的endpoint， useProxy=false时需要配置
	UseProxy      bool          `mapstructure:"use_proxy" json:"use_proxy"`             //使用代理
	ProxyDomain   string        `mapstructure:"proxy_domain" json:"proxy_domain"`       //代理域名 useProxy=true时需要配置
	Provider      Provider      `mapstructure:"provider" json:"provider"`               //底层oss系统, 如Minio(开源MinIO),Ali(阿里云OSS),Local(本地存储),MySQL(数据库存储)等
	AccessKey     string        `mapstructure:"access_key" json:"access_key"`           //oss access key
	SecretKey     string        `mapstructure:"secret_key" json:"secret_key"`           //oss secret key
	BucketName    string        `mapstructure:"bucket_name" json:"bucket_name"`         //oss bucket name
	UseSSL        bool          `mapstructure:"use_ssl" json:"use_ssl"`                 //for oss, if true use https, false:use http
	Region        string        `mapstructure:"region" json:"region"`                   //兼容s3
	SignSecret    string        `mapstructure:"sign_secret" json:"sign_secret"`         //签名秘钥,使用代理是，生成签名url时使用
	PreSignExpiry time.Duration `mapstructure:"pre_sign_expiry" json:"pre_sign_expiry"` //签名链接过期时间, 单位秒,默认2分钟
	UploadPath    string        `mapstructure:"upload_path" json:"upload_path"`         //代理上传路径 默认/api/v1/common/file/upload
	DownloadPath  string        `mapstructure:"download_path" json:"download_path"`     //代理下载路径 默认/api/v1/common/file/download
	PublicAccess  []string      `mapstructure:"public_access" json:"public_access"`     //公开访问的前缀
}

type FileUploadReq struct {
	FileContent    io.ReadCloser     `json:"-"`            //文件内容
	FileSize       int64             `json:"-"`            //文件大小 一定需要传，不传导致内存回收慢
	UploadMetadata map[string]string `json:"-"`            //上传默认
	BucketName     string            `json:"-"`            //bucketName 上传到指定的bucket, 不传取全局配置
	KeepFile       bool              `json:"-"`            //是否保持文件不关闭, 默认关闭
	ModuleName     string            `json:"module_name"`  //模块名 用于生成objectKey
	FuncName       string            `json:"func_name"`    //功能名 用于生成objectKey
	FileName       string            `json:"file_name"`    //文件名
	StorageType    StorageType       `json:"storage_type"` //文件存储类型
	UseDate        *bool             `json:"use_date"`     //使用日期文件夹
	KeyOrder       KeyOrder          `json:"key_order"`    //object key的顺序, 支持DataOrder和ModuleOrder
}

type FileUploadInfo struct {
	ObjectKey string `json:"object_key"` //object key
	FileSize  int64  `json:"file_size"`  //上传文件大小
	ETag      string `json:"e_tag"`      //实体标签
}

type SignUploadReq struct {
	ModuleName      string        `json:"module_name"`  //模块名
	FuncName        string        `json:"func_name"`    //功能名
	StorageType     StorageType   `json:"storage_type"` //文件存储类型
	FileName        string        `json:"file_name"`    //文件名
	UseDate         *bool         `json:"use_date"`     //使用日期文件夹
	KeyOrder        KeyOrder      `json:"key_order"`    //object key的顺序, 支持DataOrder和ModuleOrder
	Expiry          time.Duration `json:"expiry"`       //签名有效时间，不传使用全局配置，默认2分钟
	SignSecret      string        `json:"-"`            //签名的密钥, 不传使用全局配置
	UploadProxyHost string        `json:"-"`            //上传代理 host, 不传取全局配置中的ProxyDomain
	UseProxy        *bool         `json:"-"`            //是否使用代理，默认生成的上传链接根据全局配置
}

type SignUploadResp struct {
	OriginalFileName string            `json:"original_file_name"` //原文件名
	ObjectKey        string            `json:"object_key"`         //object key
	SignURL          string            `json:"sign_url"`           //上传url
	Headers          map[string]string `json:"headers"`            //上传header
	ExpireTime       int64             `json:"expire_time"`        //过期时间
	Provider         Provider          `json:"provider"`           //上传接口实现Local:使用本地上传, Minio: 前端直传Minio, Ali: 前端直传ali oss
}

type SignDownloadReq struct {
	ObjectKey       string        `json:"object_key"` //object key
	Expiry          time.Duration `json:"expiry"`     //签名有效时间，不传使用全局配置，默认2分钟
	BucketName      string        `json:"-"`          //bucket 不传取全局配置
	SignSecret      string        `json:"-"`          //签名的密钥, 不传使用全局配置
	UploadProxyHost string        `json:"-"`          //上传代理 host, 不传取全局配置中的ProxyDomain
	UseProxy        *bool         `json:"-"`          //是否使用代理，默认生成的上传链接根据全局配置
	Anonymous       *bool         `json:"-"`          //允许匿名访问
	FileName        string        `json:"file_name"`  //文件名
	Preview         bool          `json:"preview"`    //生成预览，false时生成下载链接
}

type SignDownloadResp struct {
	SignUrl   string   `json:"sign_url"`   //签名下载地址
	ObjectKey string   `json:"object_key"` //object key
	Provider  Provider `json:"provider"`   //
}

type SignDownloadMapReq struct {
	FileKey string `json:"file_key"`
	SignDownloadReq
}

type SignDownloadMapResp struct {
	SignDownloadResp
}

type FileDownloadReq struct {
	ObjectKey  string `json:"object_key"`  //文件oss key
	BucketName string `json:"bucket_name"` //指定bucket
	Preview    bool   `json:"preview"`     //是否预览
}

// uploader 文件上传
type uploader interface {
	// Upload 上传文件
	// 参数:
	//   ctx - 上下文
	//   req - 文件上传请求
	//   objectKey - oss中的文件key
	//   contentType - 文件类型
	Upload(ctx context.Context, req *FileUploadReq, objectKey, contentType string) (*FileUploadInfo, error)
}

// downloader 文件下载
type downloader interface {
	// Download 下载文件
	//  指定文件并下载
	// 参数:
	//   ctx - 上下文
	//   req - 文件下载请求
	//   filePath - 下载文件
	// 返回:
	//   error - 下载失败返回
	Download(ctx context.Context, req *FileDownloadReq, filePath string) error

	// DownloadAsReader 下载文件
	//   下载并返回reader
	// 参数:
	//   ctx - 上下文
	//   req - 文件下载请求
	// 返回
	//   io.Reader - 文件流
	//   error - 下载失败时返回
	DownloadAsReader(ctx context.Context, req *FileDownloadReq) (io.ReadCloser, error)
}

type uploaderDownloader interface {
	uploader
	downloader
}

// signer 文件签名(直传模式)
// 由各provider实现, 生成前端直接访问底层oss的预签名URL
// 仅在useProxy=false时生效; 未实现该接口的provider保持原有行为(返回nil,nil)
type signer interface {
	// PresignUpload 生成直传上传的预签名URL
	// 参数:
	//   ctx - 上下文
	//   objectKey - oss中的文件key
	//   contentType - 文件类型, 前端上传时需携带相同的Content-Type
	//   expiry - 签名有效时长, 数值单位为秒(与代理模式约定一致)
	PresignUpload(ctx context.Context, objectKey, contentType string, expiry time.Duration) (string, error)

	// PresignDownload 生成直传下载的预签名URL
	// 参数:
	//   ctx - 上下文
	//   req - 签名下载请求
	//   expiry - 签名有效时长, 数值单位为秒
	//   anonymous - 匿名访问, true时返回未签名的公开访问URL
	PresignDownload(ctx context.Context, req *SignDownloadReq, expiry time.Duration, anonymous bool) (string, error)
}

// WxObjectStorageService wx文件存储服务
type WxObjectStorageService interface {
	// Upload 文件上传
	// 参数:
	//   ctx - 上下文
	//   req - 文件上传请求
	// 返回:
	//   FileUploadInfo - upload result
	//   error - 上传失败返回
	Upload(ctx context.Context, req *FileUploadReq) (*FileUploadInfo, error)

	// UploadWithObjectKey 文件上传，指定object key
	//   如果指定的object key已经存在，则覆盖文件
	// 参数:
	//   ctx - 上下文
	//   req - 文件上传请求
	//   objectKey - 指定的oss object key
	// 返回:
	//   FileUploadInfo - upload result
	//   error - 上传失败返回
	UploadWithObjectKey(ctx context.Context, req *FileUploadReq, objectKey string) (*FileUploadInfo, error)

	// Download 下载文件
	// 参数:
	//   ctx - 上下文
	//   req - 文件下载请求
	// 返回:
	//   io.ReadCloser - 文件下载
	//   error - 下载失败时返回
	Download(ctx context.Context, req *FileDownloadReq) (io.ReadCloser, error)

	// DownloadFile 下载文件
	// 参数:
	//   ctx - 上下文
	//   req - 文件下载请求
	//   targetFilePath - 下载路径
	// 返回:
	//   error - 下载失败时返回
	DownloadFile(ctx context.Context, req *FileDownloadReq, targetFilePath string) error

	// PreSignUpload 上传签名
	//   生成上传签名信息
	// 参数:
	//   ctx - 上下文
	//   req - 签名请求
	// 返回:
	//   *SignUploadResp - 签名信息
	//   error - 签名失败返回
	PreSignUpload(ctx context.Context, req *SignUploadReq) (*SignUploadResp, error)

	// BatchPreSignUpload 批量生成上传签名
	// 参数:
	//   ctx - 上下文
	//   req - 签名请求
	// 返回:
	//   []*SignUploadResp - 签名信息
	//   error - 签名失败返回
	BatchPreSignUpload(ctx context.Context, req []*SignUploadReq) ([]*SignUploadResp, error)

	// PreSignDownload 下载签名
	//   生成下载签名信息
	// 参数:
	//   ctx - 上下文
	//   req - 签名请求
	// 返回:
	//   *SignDownloadResp - 签名信息
	//   error - 签名失败时返回
	PreSignDownload(ctx context.Context, req *SignDownloadReq) (*SignDownloadResp, error)

	// BatchPreSignDownload 下载签名
	//   生成下载签名信息
	// 参数:
	//   ctx - 上下文
	//   reqs - 批量签名请求
	// 返回:
	//   []*SignDownloadResp - 签名信息
	//   error - 签名失败时返回
	BatchPreSignDownload(ctx context.Context, reqs []*SignDownloadReq) ([]*SignDownloadResp, error)

	// SignDownloadMap 下载签名
	//   生成签名map
	// 参数:
	//   ctx - 上下文
	//   reqs - 批量签名请求
	// 返回:
	//   map[string]*SignDownloadResp - 签名信息
	//   error - 签名失败时返回
	SignDownloadMap(ctx context.Context, reqs []*SignDownloadMapReq) (map[string]*SignDownloadResp, error)
}

// New 创建存储服务
func New(cfg *WxOssConfig, logger logger.Logger) (WxObjectStorageService, error) {
	if cfg == nil {
		return nil, InvalidCfgError
	}

	p := detectProvider(cfg)

	srv := &wxObjectStorageService{
		WxOssConfig: WxOssConfig{
			Provider:      p,
			UseProxy:      cfg.UseProxy,
			PreSignExpiry: cfg.PreSignExpiry,
			PublicAccess:  cfg.PublicAccess,
			SignSecret:    "luckboy",
		},
		logger: logger,
	}
	var err error
	var ud uploaderDownloader
	switch p {
	case MinIo:
		ud, err = newMinioObjectStorageService(cfg)
	case Ali:
		ud, err = newAliObjectStorageService(cfg)
	default:
		return nil, InvalidProvider
	}
	if err != nil {
		return nil, err
	}
	srv.uploaderDownloader = ud

	if strings.TrimSpace(cfg.SignSecret) != "" {
		srv.SignSecret = cfg.SignSecret
	}

	if strings.TrimSpace(cfg.DownloadPath) == "" {
		srv.DownloadPath = DownloadPath
	}
	if strings.TrimSpace(cfg.UploadPath) == "" {
		srv.UploadPath = UploadPath
	}

	return srv, nil
}

// detectProvider 检测provider
func detectProvider(cfg *WxOssConfig) Provider {
	if cfg.Provider != "" {
		return cfg.Provider
	}
	return MinIo
}

type wxObjectStorageService struct {
	uploaderDownloader
	WxOssConfig
	logger logger.Logger
}

// Upload 文件上传
// 参数:
//
//	ctx - 上下文
//	req - 文件上传请求
//
// 返回:
//
//	FileUploadInfo - upload result
//	error - 上传失败返回
func (s *wxObjectStorageService) Upload(ctx context.Context, req *FileUploadReq) (*FileUploadInfo, error) {
	file := req.FileContent
	defer file.Close()
	objectKey, ext := FormatObjectKey(req.StorageType, req.ModuleName, req.FuncName, req.FileName, req.UseDate, req.KeyOrder)
	ct := DetectContentType(ext)
	res, err := s.uploaderDownloader.Upload(ctx, req, objectKey, ct)
	return res, err
}

// UploadWithObjectKey 文件上传，指定object key
//
//	如果指定的object key已经存在，则覆盖文件
//
// 参数:
//
//	ctx - 上下文
//	req - 文件上传请求
//	objectKey - 指定的oss object key
//
// 返回:
//
//	FileUploadInfo - upload result
//	error - 上传失败返回
func (s *wxObjectStorageService) UploadWithObjectKey(ctx context.Context, req *FileUploadReq, objectKey string) (*FileUploadInfo, error) {
	file := req.FileContent
	if !req.KeepFile {
		defer file.Close()
	}
	if strings.TrimSpace(objectKey) == "" {
		return nil, InvalidKey
	}
	ext := filepath.Ext(req.FileName)
	ct := DetectContentType(ext)
	res, err := s.uploaderDownloader.Upload(ctx, req, objectKey, ct)
	return res, err
}

// isLocal 是否是本地系统(非oss系统),如:Local,MySQL等
func (s *wxObjectStorageService) isLocal() bool {
	return s.Provider == Local
}

// PreSignUpload 上传签名
//
//	生成上传签名信息
//
// 参数:
//
//	ctx - 上下文
//	req - 签名请求
//
// 返回:
//
//	SignUploadResp - 签名信息
//	error - 签名失败返回
func (s *wxObjectStorageService) PreSignUpload(ctx context.Context, req *SignUploadReq) (*SignUploadResp, error) {
	objectKey, ext := FormatObjectKey(req.StorageType, req.ModuleName, req.FuncName, req.FileName, req.UseDate, req.KeyOrder)
	expiry := req.Expiry
	if expiry == 0 {
		expiry = s.PreSignExpiry
	}

	contentType := DetectContentType(ext)

	headers := map[string]string{
		"Content-Type":        contentType,
		"Content-Disposition": fmt.Sprintf("attachment;filename=%s", url.PathEscape(req.FileName)),
	}

	useProxy := s.UseProxy
	//请求中的useProxy优先级高
	if req.UseProxy != nil {
		useProxy = *req.UseProxy
	}

	if useProxy || s.isLocal() {
		signSecret := s.SignSecret
		if strings.TrimSpace(req.SignSecret) != "" {
			signSecret = req.SignSecret
		}
		utc := time.Now().Unix()
		hash := hmac.New(sha256.New, []byte(signSecret))
		//object key|utc|expiry
		hash.Write([]byte(fmt.Sprintf("%s%d%d", objectKey, utc, expiry)))
		sig := fmt.Sprintf("%x", hash.Sum(nil))
		encodeKey := url.QueryEscape(objectKey)
		signUrl := fmt.Sprintf("%s?objectKey=%s&X-Amz-Expiry=%d&X-Date=%d&X-Signature=%s&X-ModuleName=%s&X-FuncName=%s&X-StorageType=%s&fileName=%s",
			s.UploadPath, encodeKey, expiry, utc, sig, req.ModuleName, req.FuncName, req.StorageType, url.QueryEscape(req.FileName))
		return &SignUploadResp{
			OriginalFileName: req.FileName,
			ObjectKey:        objectKey,
			SignURL:          signUrl,
			Headers:          headers,
			ExpireTime:       int64(expiry),
			Provider:         Local,
		}, nil
	}

	//直传模式: 委托底层provider生成直接访问oss的预签名URL
	if sg, ok := s.uploaderDownloader.(signer); ok {
		if expiry <= 0 {
			expiry = DefaultPreSignExpiry
		}
		signUrl, err := sg.PresignUpload(ctx, objectKey, contentType, expiry)
		if err != nil {
			return nil, err
		}
		return &SignUploadResp{
			OriginalFileName: req.FileName,
			ObjectKey:        objectKey,
			SignURL:          signUrl,
			Headers:          headers,
			ExpireTime:       int64(expiry),
			Provider:         s.Provider,
		}, nil
	}
	return nil, nil
}

// BatchPreSignUpload 批量生成上传签名
//
//	生成上传签名信息
//
// 参数:
//
//	ctx - 上下文
//	reqs - 签名请求切片
//
// 返回:
//
//	[]*SignUploadResp - 签名信息
//	error - 签名失败返回
func (s *wxObjectStorageService) BatchPreSignUpload(ctx context.Context, reqs []*SignUploadReq) ([]*SignUploadResp, error) {
	if len(reqs) == 0 {
		return nil, nil
	}
	var resps = make([]*SignUploadResp, 0, len(reqs))
	for _, req := range reqs {
		res, err := s.PreSignUpload(ctx, req)
		if err != nil {
			return nil, err
		}
		resps = append(resps, res)
	}
	return resps, nil
}

// isAnonymous
func (s *wxObjectStorageService) isAnonymous(objectKey string, anonymous *bool) bool {
	if anonymous != nil {
		return *anonymous
	}
	for _, p := range s.PublicAccess {
		if strings.HasPrefix(objectKey, p) {
			return true
		}
	}
	return false
}

// PreSignDownload 下载签名
//
//	生成下载签名信息
//
// 参数:
//
//	ctx - 上下文
//	req - 签名请求
//
// 返回:
//
//	SignDownloadResp - 签名信息
//	error - 签名失败时返回
func (s *wxObjectStorageService) PreSignDownload(ctx context.Context, req *SignDownloadReq) (*SignDownloadResp, error) {
	useProxy := s.UseProxy
	//请求中的useProxy优先级高
	if req.UseProxy != nil {
		useProxy = *req.UseProxy
	}

	if !useProxy && !s.isLocal() {
		//直传模式: 委托底层provider生成直接访问oss的预签名URL
		if sg, ok := s.uploaderDownloader.(signer); ok {
			expiry := s.PreSignExpiry
			if req.Expiry > 0 {
				expiry = req.Expiry
			}
			if expiry <= 0 {
				expiry = DefaultPreSignExpiry
			}
			anon := s.isAnonymous(req.ObjectKey, req.Anonymous)
			signUrl, err := sg.PresignDownload(ctx, req, expiry, anon)
			if err != nil {
				return nil, err
			}
			return &SignDownloadResp{
				SignUrl:   signUrl,
				Provider:  s.Provider,
				ObjectKey: req.ObjectKey,
			}, nil
		}
		return nil, nil
	}

	signSecret := s.SignSecret
	if strings.TrimSpace(req.SignSecret) != "" {
		signSecret = req.SignSecret
	}
	objectKey := req.ObjectKey

	utc := time.Now().Unix()

	expiry := s.PreSignExpiry
	if req.Expiry > 0 {
		expiry = req.Expiry
	}

	anon := s.isAnonymous(objectKey, req.Anonymous)

	fileName := req.FileName
	if strings.TrimSpace(req.FileName) == "" {
		fileName = ExtractFileName(objectKey)
	}

	sig := Hmac(fmt.Sprintf("%s%d%d%v", objectKey, utc, expiry, anon), signSecret)
	encodeKey := url.QueryEscape(objectKey)
	signUrl := fmt.Sprintf("%s?objectKey=%s&X-Amz-Expiry=%d&X-Date=%d&X-Anonymous=%v&X-Signature=%s&fileName=%s&preview=%v",
		s.DownloadPath, encodeKey, expiry, utc, anon, sig, url.QueryEscape(fileName), req.Preview)
	return &SignDownloadResp{
		SignUrl:   signUrl,
		Provider:  Local,
		ObjectKey: objectKey,
	}, nil
}

// BatchPreSignDownload 下载签名
//
//	生成下载签名信息
//
// 参数:
//
//	ctx - 上下文
//	reqs - 批量签名请求
//
// 返回:
//
//	[]*SignDownloadResp - 签名信息
//	error - 签名失败时返回
func (s *wxObjectStorageService) BatchPreSignDownload(ctx context.Context, reqs []*SignDownloadReq) ([]*SignDownloadResp, error) {
	if len(reqs) == 0 {
		return nil, nil
	}
	var resps = make([]*SignDownloadResp, 0, len(reqs))
	for _, req := range reqs {
		res, err := s.PreSignDownload(ctx, req)
		if err != nil {
			return nil, err
		}
		resps = append(resps, res)
	}
	return resps, nil
}

// Download 下载文件
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
//
// 返回:
//
//	io.ReadCloser - 文件下载
//	error - 下载失败时返回
func (s *wxObjectStorageService) Download(ctx context.Context, req *FileDownloadReq) (io.ReadCloser, error) {
	return s.DownloadAsReader(ctx, req)
}

// DownloadFile 下载文件
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
//	targetFilePath - 下载路径
//
// 返回:
//
//	error - 下载失败时返回
func (s *wxObjectStorageService) DownloadFile(ctx context.Context, req *FileDownloadReq, targetFilePath string) error {
	return s.uploaderDownloader.Download(ctx, req, targetFilePath)
}

// SignDownloadMap 下载签名
//
//	生成签名map
//
// 参数:
//
//	ctx - 上下文
//	reqs - 批量签名请求
//
// 返回:
//
//	map[string]*SignDownloadResp - 签名信息
//	error - 签名失败时返回
func (s *wxObjectStorageService) SignDownloadMap(ctx context.Context, reqs []*SignDownloadMapReq) (map[string]*SignDownloadResp, error) {
	ret := map[string]*SignDownloadResp{}
	if len(reqs) == 0 {
		return ret, nil
	}
	for _, req := range reqs {
		res, err := s.PreSignDownload(ctx, &req.SignDownloadReq)
		if err != nil {
			return nil, err
		}
		ret[req.FileKey] = res
	}
	return ret, nil
}
