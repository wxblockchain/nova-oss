package wos

type UploadReq struct {
	ObjectKey   string      `form:"objectKey"`     //存储对象key
	ModuleName  string      `form:"X-ModuleName"`  //模块
	FuncName    string      `form:"X-FuncName"`    //功能
	FileName    string      `form:"fileName"`      //文件名
	Date        int64       `form:"X-Date"`        //key生成的时间
	Signature   string      `form:"X-Signature"`   //签名
	Expiry      int64       `form:"X-Amz-Expiry"`  //过期时间，单位秒
	StorageType StorageType `form:"X-StorageType"` //存储类型
}

type DownloadReq struct {
	ObjectKey string `form:"objectKey"`    //存储对象key
	FileName  string `form:"fileName"`     //文件名
	Date      int64  `form:"X-Date"`       //key生成时间
	Anon      bool   `form:"X-Anonymous"`  //是否允许匿名访问
	Expiry    int64  `form:"X-Amz-Expiry"` //过期时间，单位秒
	Signature string `form:"X-Signature"`  //签名
}

type UploadSignReq struct {
	ModuleName  string      `json:"module_name"`                                     //模块名
	FuncName    string      `json:"func_name"`                                       //功能名
	StorageType StorageType `json:"storage_type" binding:"required,oneof=temp perm"` //文件存储类型
	FileName    string      `json:"file_name" binding:"required,max=300"`            //文件名
}

type UploadSignResp struct {
	OriginalFileName string            `json:"original_file_name"` //原文件名
	ObjectKey        string            `json:"object_key"`         //object key
	SignURL          string            `json:"sign_url"`           //上传url
	Headers          map[string]string `json:"headers"`            //上传header
	ExpireTime       int64             `json:"expire_time"`        //过期时间
	Provider         Provider          `json:"provider"`           //上传提供方
}

type DownloadSignReq struct {
	ObjectKey string `json:"object_key" binding:"required,max=300"` //object key
	FileName  string `json:"file_name"`                             //文件名
	Preview   bool   `json:"preview"`                               //生成预览，false时生成下载链接
}

type DownloadSignResp struct {
	SignUrl   string `json:"sign_url"`   //签名下载地址
	ObjectKey string `json:"object_key"` //object key
}
