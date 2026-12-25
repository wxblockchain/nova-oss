package wos

import (
	"github.com/google/uuid"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type KeyOrder int32

const (
	//DateOrder 日期在前
	DateOrder KeyOrder = iota
	//ModuleOrder 模块在前
	ModuleOrder

	UnclaimedModule = "unclaimed"
)

var fileNameRegexp = regexp.MustCompile("[,， ]")

// FormatFileName 处理文件名中 [空格|，|,]
// 另外针对文件名长度进行了限制 总长度不能超过100
func FormatFileName(originFileName string) string {
	originFileName = fileNameRegexp.ReplaceAllString(originFileName, "")
	ext := filepath.Ext(originFileName)
	filename := strings.TrimSuffix(originFileName, ext)
	runes := []rune(filename)
	if len(runes) > 100 {
		runes = runes[:100]
	}
	return string(runes) + ext
}

// FormatObjectKey 生成object key
// 生成的格式:
//   - [temp|perm]/yyyy/MM/dd/moduleName/funcName/uuid-fileName dateOrder 日期在前
//   - [temp|perm]/moduleName/funcName/yyyy/MM/dd/uuid-fileName moduleOrder 模块在前
//
// 默认格式 [temp|perm]/yyyy/MM/dd/moduleName/funcName/uuid-fileName
//
// 参数:
//
//	storageType - 存储类型, 临时:temp, 永久:perm
//	moduleName - 模块名 允许为空, 为空时归属到unclaimed下
//	funcName  - 功能名, 允许为空
//	fileName - 文件名
//	useDate - 使用日期格式分隔, 默认yyyy/MM/dd 即按年、月、日建立文件夹
//	order - key的顺序， DateOrder: 时间在前
//
// 返回
//
//	string - object key
//	string - file ext
func FormatObjectKey(storageType StorageType, moduleName, funcName, fileName string, useDate *bool, order KeyOrder) (string, string) {
	dateDir := ""
	withDate := true
	if useDate != nil {
		withDate = *useDate
	}
	if withDate {
		dateDir = time.Now().Format("2006/01/02")
	}

	funcName = strings.ReplaceAll(funcName, " ", "")
	moduleName = strings.ReplaceAll(moduleName, " ", "")
	dirs := []string{string(storageType)}

	if order == DateOrder && withDate {
		dirs = append(dirs, dateDir)
	}

	//拼接module名，没有则使用默认unclaimed
	if moduleName != "" {
		dirs = append(dirs, moduleName)
	} else {
		dirs = append(dirs, UnclaimedModule)
	}
	//拼接功能
	if funcName != "" {
		dirs = append(dirs, funcName)
	}

	//模块优先时，最后拼接日期文件夹
	if order == ModuleOrder && withDate {
		dirs = append(dirs, dateDir)
	}

	fileName = FormatFileName(fileName)
	if fileName != "" {
		fileName = uuid.NewString() + "-" + fileName
	} else {
		fileName = uuid.NewString()
	}

	ext := filepath.Ext(fileName)
	dirs = append(dirs, fileName)

	//return fmt.Sprintf("%s/%s/%s/%s", storageType, dateDir, moduleName, funcName)
	return strings.Join(dirs, "/"), ext
}
