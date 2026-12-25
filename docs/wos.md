# WOS(wx object storage util)

## 1. 配置

使用代理签名时，请在部署环境中配置独立的 `sign_secret`，并为签名与验签服务配置相同的值。内置默认值已公开，仅用于示例。

```yaml
  endpoint: localhost:9000 #oss endpoint 内部endpoint，如k8s部署，则配置provider的k8s域名
  sign_endpoint: files.example.com #sign endpoint 用于生成签名的endpoint，需要配置外部可以访问的endpoint， useProxy=false时需要配置
  use_proxy: false #使用代理，不直接访问文件系统，通过代理访问 和sign_endpoint 二选一
  proxy_domain:  #代理域名 useProxy=true时需要配置, 一般是配置项目的域名, 如果多个域名共用后端服务，则不要配置
  provider: #底层oss系统, 如minio(开源MinIO),ali(阿里云OSS),local(本地存储),mysql(数据库存储)等
  access_key: #oss access key
  secret_key: #oss secret key
  bucket_name: #oss bucket name
  use_ssl: #for oss, if true use https, false:use http 
  region: #兼容s3, minio/s3时支持配置
  sign_secret: #签名秘钥, 使用代理是，生成签名url时使用
  pre_sign_expiry: #签名链接过期时间, 单位秒， 默认2分钟
  upload_path: #代理上传路径 不配置 默认/api/v1/common/file/upload
  download_path: #代理下载路径 不配置 默认/api/v1/common/file/download
```

## 2. 使用

### 2.1. 后端服务配置

#### 2.1.1. 外部服务(对外提供http接口， 允许通过http接口下载和上传)

```go
//先初始化默认
wos.InitDefault(logger, *WxOssConfig)

//注册上传下载接口 
wos.RegisterDownloadUploadApi(r *gin.RouterGroup, logger)

//注册签名接口
wos.RegisterSignApi(r *gin.RouterGroup, logger)
```

#### 2.1.2. 内部服务配置
内部服务，仅初始
```go
//先初始化默认
wos.InitDefault(logger, *WxOssConfig)

//使用api操作 示例
wos.Default.Upload(ctx, ...)
wos.Default.Download(ctx, ....)
```

### 2.2. 前端上传文件

```javascript
// 1. 获取上传签名
POST /api/v1/common/file/generate-upload-sign-url
    
// 1.1. 请求参数, 支持批量获取    
[{
    "module_name": "",  //模块名    和后端确认
    "func_name": "",    //子功能名  和后端确认
    "storage_type": "", //存储类型 temp:临时, perm:永久, 和后端/产品确认
    "file_name": ""     //上传的文件名 最大300
}]

//1.2. 响应
[{
    "original_file_name": "", //原始文件名
    "object_key": "",         //生成的文件key，用于第三步
    "sign_url": "",           //上传地址, 用于第二步
    "headers": {},            //上传的header，用于第二步
    "expire_time": "",        //过期时间
    "provider": "",           //文件系统 local, minio, ali, 用于第二步上传判断
}]


// 2. 调用上传文件 , 请求地址
// 根据provider 判断
// minio/local 使用put
PUT sign_url  //1.2. 返回的url


// 3. 调用业务接口 保存object_key

```

### 2.3. 前端下载文件

#### 2.3.1. 从后端获取到object_key

```javascript
// 1. 生成签名下载
POST /api/v1/common/file/generate-sign-download-url
// 1.1. 请求
[{
    "object_key": "", //文件的key
    "file_name": "",  //可以指定下载的文件名
    "preview": bool   //是否预览，true-预览，false-下载
}]

// 1.2. 响应
[{
    "sign_url": "",  //用于第二步
    "object_key": "" //请求中的object_key，原样返回
}]

// 2. 
GET sign_url //1.2响应的url

```

#### 2.3.2. 后端直接生成sign_url

```go
res, err = wos.Default.PreSignDownload(ctx, ...)
//取res.SignUrl 和业务数据一起返回给前端
```

```javascript
GET sign_url //后端返回的sign_url
```