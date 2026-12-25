package wos

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"regexp"
)

var (
	ContentTypeMap = map[string]string{
		".pdf":  "application/pdf",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".zip":  "application/zip",
		".rar":  "application/x-compressed",
	}
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}-`)

// DetectContentType 从文件扩展名检测content-type
func DetectContentType(ext string) string {
	if ct, ok := ContentTypeMap[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

// ExtractFileName 从object key中解析文件名
func ExtractFileName(objectKey string) string {
	fileName := filepath.Base(objectKey)
	if uuidRegex.MatchString(fileName) {
		return fileName[37:]
	}
	return fileName
}

func Hmac(msg, signSecret string) string {
	hash := hmac.New(sha256.New, []byte(signSecret))
	hash.Write([]byte(msg))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func IsHmacMatch(msg, signSecret, sig string) bool {
	return Hmac(msg, signSecret) == sig
}
