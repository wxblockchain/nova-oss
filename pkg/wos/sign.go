package wos

import (
	"errors"
	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/china-wanxiang-blockchain/nova-common/model/resp"
	"github.com/china-wanxiang-blockchain/nova-common/tea"
	"github.com/gin-gonic/gin"
)

// RegisterSignApi 注册签名接口
func RegisterSignApi(r *gin.RouterGroup, logger logger.Logger) error {
	if Default == nil {
		err := errors.New("default WxObjectStorageService is nil, please call InitDefault first")
		logger.WithError(err).Error("default WxObjectStorageService init fail")
		return err
	}

	r.POST(SignDownloadPath, signDownload)

	r.POST(SignUploadPath, signUpload)
	return nil
}

// signDownload 签名下载
func signDownload(c *gin.Context) {
	var reqs []DownloadSignReq
	if err := c.ShouldBindJSON(&reqs); err != nil {
		log.WithError(err).Error("生成文件下载传预签名URL：请求参数绑定失败")
		resp.BadRequest(c, err)
		return
	}

	if len(reqs) == 0 {
		resp.Success(c, nil)
		return
	}

	signReqs := make([]*SignDownloadReq, 0, len(reqs))
	for _, req := range reqs {
		signReqs = append(signReqs, &SignDownloadReq{
			ObjectKey: req.ObjectKey,
			FileName:  req.FileName, //文件名
			Preview:   req.Preview,  //生成预览，false时生成下载链接
		})
	}

	resps, err := Default.BatchPreSignDownload(c.Request.Context(), signReqs)
	if err != nil {
		log.WithError(err).Error("batch sign fail")
		resp.Fail(c, errcode.New(errcode.SignDownloadError))
		return
	}

	ress := make([]*DownloadSignResp, 0, len(resps))
	for _, res := range resps {
		ress = append(ress, &DownloadSignResp{
			SignUrl:   res.SignUrl,
			ObjectKey: res.ObjectKey,
		})
	}
	resp.Success(c, ress)
}

// signUpload 签名上传
func signUpload(c *gin.Context) {
	var reqs []UploadSignReq
	if err := c.ShouldBindJSON(&reqs); err != nil {
		log.WithError(err).Error("生成文件上传预签名URL：请求参数绑定失败")
		resp.BadRequest(c, err)
		return
	}

	if len(reqs) < 1 {
		resp.Success(c, nil)
		return
	}

	signReqs := make([]*SignUploadReq, 0, len(reqs))
	for _, req := range reqs {
		signReqs = append(signReqs, &SignUploadReq{
			ModuleName:  req.ModuleName,
			FuncName:    req.FuncName,
			StorageType: req.StorageType,
			FileName:    req.FileName,
			KeyOrder:    DateOrder,
			UseDate:     tea.Bool(true),
		})
	}
	preSignUpload, err := Default.BatchPreSignUpload(c.Request.Context(), signReqs)
	if err != nil {
		log.WithError(err).Error("sign upload request fail")
		resp.Fail(c, errcode.New(errcode.SignUploadError))
		return
	}

	ress := make([]*UploadSignResp, 0, len(preSignUpload))
	for _, res := range preSignUpload {
		ress = append(ress, &UploadSignResp{
			OriginalFileName: res.OriginalFileName,
			ObjectKey:        res.ObjectKey,
			SignURL:          res.SignURL,
			Headers:          res.Headers,
			ExpireTime:       res.ExpireTime,
			Provider:         res.Provider,
		})
	}
	resp.Success(c, ress)
}
