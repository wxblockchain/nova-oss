// Copyright 2017 The Wx. All rights reserved.
// Package wos implements access to oss(minio/s3/ali oss/other)

package wos

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type minioObjectStorageService struct {
	client *minio.Client
	bucket string
}

func newMinioObjectStorageService(cfg *WxOssConfig) (*minioObjectStorageService, error) {
	// 初始化MinIO客户端
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, err
	}
	return &minioObjectStorageService{
		client: client,
		bucket: cfg.BucketName,
	}, nil
}

// Upload 上传文件
// 参数:
//
//	ctx - 上下文
//	req - 文件上传请求
//	objectKey - oss中的文件key
//	contentType - 文件类型
func (m *minioObjectStorageService) Upload(ctx context.Context, req *FileUploadReq, objectKey, contentType string) (*FileUploadInfo, error) {
	metadata := map[string]string{}
	metadata["upload-time"] = fmt.Sprintf("%d", time.Now().Unix())
	metadata["storage-type"] = string(req.StorageType)
	metadata["module-name"] = req.ModuleName
	metadata["original-filename"] = req.FileName
	for k, v := range req.UploadMetadata {
		metadata[k] = v
	}

	bucket := m.bucket
	if strings.TrimSpace(req.BucketName) != "" {
		bucket = req.BucketName
	}

	// 获取Content-Type
	info, err := m.client.PutObject(ctx, bucket, objectKey, req.FileContent, req.FileSize, minio.PutObjectOptions{
		ContentType:  contentType,
		UserMetadata: metadata,
	})
	if err != nil {
		return nil, err
	}
	return &FileUploadInfo{
		ObjectKey: objectKey,
		ETag:      info.ETag,
		FileSize:  info.Size,
	}, nil
}

// Download 下载文件
//
//	指定文件并下载
//
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
//	filePath - 下载文件
//
// 返回:
//
//	error - 下载失败返回
func (m *minioObjectStorageService) Download(ctx context.Context, req *FileDownloadReq, filePath string) error {
	bucket := m.bucket
	if strings.TrimSpace(req.BucketName) != "" {
		bucket = req.BucketName
	}
	object, err := m.client.GetObject(ctx, bucket, req.ObjectKey, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer func() {
		_ = object.Close()
	}()
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	_, err = io.Copy(file, object)
	return err
}

// DownloadAsReader 下载文件
//
//	下载并返回reader
//
// 参数:
//
//	ctx - 上下文
//	req - 文件下载请求
func (m *minioObjectStorageService) DownloadAsReader(ctx context.Context, req *FileDownloadReq) (io.ReadCloser, error) {

	bucket := m.bucket
	if strings.TrimSpace(req.BucketName) != "" {
		bucket = req.BucketName
	}
	object, err := m.client.GetObject(ctx, bucket, req.ObjectKey, minio.GetObjectOptions{})
	return object, err
}
