package wos

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/china-wanxiang-blockchain/nova-common/errcode"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/china-wanxiang-blockchain/nova-common/model/resp"
	"github.com/gin-gonic/gin"
)

type config struct {
	signSecret string
}

var log logger.Logger

var cfg config

// RegisterDownloadUploadApi 注册上传下载接口
func RegisterDownloadUploadApi(g *gin.RouterGroup, logger logger.Logger) error {
	if Default == nil {
		err := errors.New("default WxObjectStorageService is nil, please call InitDefault first")
		logger.WithError(err).Error("default WxObjectStorageService init fail")
		return err
	}
	uploadPath := ossConfig.UploadPath
	downloadPath := ossConfig.DownloadPath
	cfg.signSecret = ossConfig.SignSecret
	log = logger
	if strings.TrimSpace(uploadPath) == "" {
		uploadPath = UploadPath
	}
	if strings.TrimSpace(downloadPath) == "" {
		downloadPath = DownloadPath
	}
	g.PUT(uploadPath, upload)
	g.GET(downloadPath, download)
	return nil
}

// upload 文件上传
// @Summary 文件上传
// @Description 文件上传
// @Tags 公共组件-文件管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param
// @Success 200 {object} resp.BaseResp{data=UploadReq} ""
// @Router /api/v1/common/file/upload [get]
func upload(c *gin.Context) {
	//object key|utc|expiry
	var req UploadReq
	if err := c.ShouldBindQuery(&req); err != nil {
		log.WithError(err).Error("bind param error")
		resp.BadRequest(c, err)
		return
	}
	if !IsHmacMatch(fmt.Sprintf("%s%d%d", req.ObjectKey, req.Date, req.Expiry), cfg.signSecret, req.Signature) {
		log.WithFields(map[string]interface{}{
			"object_key": req.ObjectKey,
			"file_name":  req.FileName,
			"date":       req.Date,
			"expiry":     req.Expiry,
		}).Error("invalid signature")
		resp.Fail(c, errcode.New(errcode.InvalidSignature))
		return
	} else {
		//验证码有效期
		if time.Unix(req.Date, 0).Add(time.Second * time.Duration(req.Expiry)).Before(time.Now()) {
			log.WithFields(map[string]interface{}{
				"object_key": req.ObjectKey,
				"file_name":  req.FileName,
				"date":       req.Date,
				"expiry":     req.Expiry,
			}).Error("token expired")
			resp.Fail(c, errcode.New(errcode.SignatureExpired))
			return
		}
	}

	header := c.GetHeader("content-type")

	if strings.EqualFold(header, "multipart/form-data") {
		file, fileHeader, err := c.Request.FormFile("file")
		if err != nil {
			log.WithError(err).Error("form file error")
			resp.Fail(c, errcode.New(errcode.InvalidSignature))
			return
		}
		fileName := fileHeader.Filename
		info, err := Default.UploadWithObjectKey(c.Request.Context(), &FileUploadReq{
			FileContent: file,
			FileSize:    fileHeader.Size,
			ModuleName:  req.ModuleName,
			FuncName:    req.FuncName,
			StorageType: req.StorageType,
			FileName:    fileName,
		}, req.ObjectKey)

		if err != nil {
			log.WithError(err).Error("upload failed")
			resp.Fail(c, errcode.New(errcode.UploadError))
			return
		}

		resp.Success(c, gin.H{
			"etag": info.ETag,
			"size": info.FileSize,
		})
	} else {
		fileSize := c.Request.ContentLength
		info, err := Default.UploadWithObjectKey(c.Request.Context(), &FileUploadReq{
			FileContent: c.Request.Body,
			FileSize:    fileSize,
			ModuleName:  req.ModuleName,
			FuncName:    req.FuncName,
			StorageType: req.StorageType,
			FileName:    req.FileName,
			KeepFile:    false,
		}, req.ObjectKey)

		if err != nil {
			log.WithError(err).Error("upload failed")
			resp.Fail(c, errcode.New(errcode.UploadError))
			return
		}

		resp.Success(c, gin.H{
			"etag": info.ETag,
			"size": info.FileSize,
		})
	}
}

// download 文件下载
// @Summary 文件下载
// @Description 文件下载
// @Tags 公共组件-文件管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param
// @Success 200 {object} resp.BaseResp{data=DownloadReq} ""
// @Router /api/v1/common/file/download [put]
func download(c *gin.Context) {
	var req DownloadReq
	if err := c.ShouldBindQuery(&req); err != nil {
		resp.BadRequest(c, err)
		return
	}

	if !IsHmacMatch(fmt.Sprintf("%s%d%d%v", req.ObjectKey, req.Date, req.Expiry, req.Anon), cfg.signSecret, req.Signature) {
		log.WithFields(map[string]interface{}{
			"object_key": req.ObjectKey,
			"file_name":  req.FileName,
			"date":       req.Date,
			"expiry":     req.Expiry,
		}).Error("invalid signature")
		resp.Fail(c, errcode.New(errcode.InvalidSignature))
		return
	} else if !req.Anon {
		//验证码有效期
		if time.Unix(req.Date, 0).Add(time.Second * time.Duration(req.Expiry)).Before(time.Now()) {
			log.WithFields(map[string]interface{}{
				"object_key": req.ObjectKey,
				"file_name":  req.FileName,
				"date":       req.Date,
				"expiry":     req.Expiry,
			}).Error("token expired")
			resp.Fail(c, errcode.New(errcode.SignatureExpired))
			return
		}
	}

	preview := strings.EqualFold(c.Query("preview"), "true")

	file, err := Default.Download(c.Request.Context(), &FileDownloadReq{
		ObjectKey: req.ObjectKey,
		Preview:   preview,
	})

	if err != nil {
		resp.Fail(c, errcode.New(errcode.DownloadError))
		return
	}
	defer file.Close()

	if preview {
		//从object key和filename解析扩展名
		ext := filepath.Ext(req.ObjectKey)
		if ext == "" {
			ext = filepath.Ext(req.FileName)
		}
		//根据扩展名设置response content-type
		contentType := DetectContentType(ext)
		c.Header("Content-Type", contentType)
	} else {
		//设置下载文件名
		c.Header("Content-Disposition", "attachment; filename="+url.PathEscape(req.FileName))
		//
		c.Header("Content-Description", "File Transfer")
		c.Header("Content-Type", "application/octet-stream")
	}

	// 禁用缓存
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expiry", "0")

	//设置
	c.Header("Transfer-Encoding", "chunked")
	// 申请4KB 缓冲区 用于写缓冲区
	bufWriter := bufio.NewWriterSize(c.Writer, 4096)

	_, err = io.Copy(bufWriter, file)
	if err != nil {
		log.WithError(err).Error("download failed")
		resp.Fail(c, errcode.New(errcode.DownloadError))
		return
	}
	if err = bufWriter.Flush(); err != nil {
		log.WithError(err).Error("download failed")
		resp.Fail(c, errcode.New(errcode.DownloadError))
		return
	}
}
