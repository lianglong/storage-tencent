# Storage Tencent - 腾讯云COS驱动

[![Go Report Card](https://goreportcard.com/badge/github.com/lianglong/storage-tencent)](https://goreportcard.com/report/github.com/lianglong/storage-tencent)
[![GoDoc](https://godoc.org/github.com/lianglong/storage-tencent?status.svg)](https://godoc.org/github.com/lianglong/storage-tencent)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

腾讯云对象存储服务(COS)驱动，用于 [github.com/lianglong/storage](https://github.com/lianglong/storage)。

## 特性

- ✅ 完整支持 Storage 接口的所有方法
- ✅ 支持预签名URL生成
- ✅ 支持批量删除优化
- ✅ 完善的错误处理
- ✅ 支持元数据提取

## 安装

```bash
go get github.com/lianglong/storage
go get github.com/lianglong/storage-tencent
```

## 快速开始

### 1. 基本使用

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/lianglong/storage"
    _ "github.com/lianglong/storage-tencent"
)

func main() {
    // 创建配置
    config := storage.Config{
        Driver:          "tencent",
        AccessKeyID:     "your-secret-id",      // SecretId
        AccessKeySecret: "your-secret-key",     // SecretKey
        Region:          "ap-guangzhou",
        Bucket:          "my-bucket-1250000000", // Bucket名称（带APPID）
        UseSSL:          true,
    }

    // 创建客户端
    client, err := storage.New(config)
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // 上传文件
    file, _ := os.Open("photo.jpg")
    defer file.Close()

    err = client.PutObject(ctx, "photos/2025/photo.jpg", file, -1, "image/jpeg")
    if err != nil {
        fmt.Printf("上传失败: %v\n", err)
        return
    }

    fmt.Println("上传成功")
}
```

### 2. 上传和下载

```go
import (
    "bytes"
    "io"
)

// 上传字节流
data := []byte("Hello, COS!")
err := client.PutObject(ctx, "text/hello.txt",
    bytes.NewReader(data), int64(len(data)), "text/plain")

// 下载到文件
reader, err := client.GetObject(ctx, "photos/2025/photo.jpg")
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

outFile, _ := os.Create("downloaded.jpg")
defer outFile.Close()
io.Copy(outFile, reader)
```

### 3. 列出和删除

```go
// 列出对象
list, err := client.ListObjects(ctx, "photos/2025/", "", 100)
if err != nil {
    log.Fatal(err)
}

for _, obj := range list.Objects {
    fmt.Printf("%s - %d bytes\n", obj.Key, obj.Size)
}

// 批量删除
keys := []string{
    "temp/file1.txt",
    "temp/file2.txt",
    "temp/file3.txt",
}
err = client.DeleteObjects(ctx, keys)
```

## 配置说明

### 必需参数

| 参数 | 说明 | 示例 |
|------|------|------|
| `Driver` | 驱动类型 | `"tencent"` |
| `AccessKeyID` | 腾讯云 SecretId | `"AKIDBRVYgq3EDybEva..."` |
| `AccessKeySecret` | 腾讯云 SecretKey | `"01DJI4c9hGsS3hO0Pa..."` |
| `Region` | 区域 | `"ap-guangzhou"` |
| `Bucket` | COS存储桶名称 | `"my-bucket-1250000000"` |

### 可选参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `UseSSL` | 是否使用HTTPS | `false` |
| `Timeout` | 超时时间 | `0`（无超时） |

### 获取配置信息

1. **SecretId 和 SecretKey**
    - 登录 [腾讯云控制台](https://console.cloud.tencent.com/)
    - 进入 [访问管理 - API密钥管理](https://console.cloud.tencent.com/cam/capi)
    - 创建或查看密钥

2. **创建 Bucket**
    - 登录 [COS 控制台](https://console.cloud.tencent.com/cos)
    - 创建 Bucket，选择区域和访问权限
    - **注意：** Bucket 名称格式为 `<BucketName>-<APPID>`，如 `my-bucket-1250000000`

3. **区域列表**
    - 广州：`ap-guangzhou`
    - 上海：`ap-shanghai`
    - 北京：`ap-beijing`
    - 成都：`ap-chengdu`
    - 重庆：`ap-chongqing`
    - 香港：`ap-hongkong`
    - 新加坡：`ap-singapore`
    - 更多区域请参考 [腾讯云地域列表](https://cloud.tencent.com/document/product/436/6224)

## 高级用法

### 1. 生成签名URL

```go
// 生成1小时有效的临时访问URL
signedURL, err := client.GetSignedURL(ctx, "private/document.pdf", time.Hour)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("临时访问URL: %s\n", signedURL)
// 可以将此URL分享给他人临时下载
```

### 2. 获取对象信息

```go
info, err := client.GetObjectInfo(ctx, "photos/2025/photo.jpg")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("大小: %d 字节\n", info.Size)
fmt.Printf("类型: %s\n", info.ContentType)
fmt.Printf("修改时间: %s\n", info.LastModified)
fmt.Printf("ETag: %s\n", info.ETag)
fmt.Printf("存储类型: %s\n", info.StorageClass)

// 自定义元数据
for key, value := range info.Metadata {
    fmt.Printf("元数据 %s: %s\n", key, value)
}
```

### 3. 分页列出大量对象

```go
prefix := "photos/"
marker := ""

for {
    list, err := client.ListObjects(ctx, prefix, marker, 1000)
    if err != nil {
        log.Fatal(err)
    }

    for _, obj := range list.Objects {
        fmt.Printf("%s - %d bytes\n", obj.Key, obj.Size)
    }

    // 检查是否还有更多数据
    if !list.IsTruncated {
        break
    }

    marker = list.NextMarker
}
```

### 4. 复制对象

```go
// 在同一个bucket内复制
err := client.CopyObject(ctx, "photos/2025/photo.jpg", "photos/backup/photo.jpg")
if err != nil {
    log.Fatal(err)
}

fmt.Println("复制成功")
```

### 5. 检查对象是否存在

```go
exists, err := client.ObjectExists(ctx, "photos/2025/photo.jpg")
if err != nil {
    log.Fatal(err)
}

if exists {
    fmt.Println("对象存在")
} else {
    fmt.Println("对象不存在")
}
```

### 6. Context 超时控制

```go
// 设置30秒超时
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

err := client.PutObject(ctx, "large-file.zip", file, -1, "application/zip")
if err == context.DeadlineExceeded {
    fmt.Println("上传超时")
}
```

## Bucket 名称格式

腾讯云 COS 的 Bucket 名称格式为：`<BucketName>-<APPID>`

例如：
- `my-photos-1250000000`
- `documents-1234567890`

其中 `APPID` 可以在 [账号信息](https://console.cloud.tencent.com/developer) 中查看。

## URL 格式

腾讯云 COS 使用虚拟主机风格的URL：

```
https://<BucketName>-<APPID>.cos.<Region>.myqcloud.com/<ObjectKey>
```

例如：
```
https://my-bucket-1250000000.cos.ap-guangzhou.myqcloud.com/photos/2025/photo.jpg
```

## 存储类型

腾讯云 COS 支持多种存储类型：

- **标准存储 (STANDARD)** - 高可靠、低时延、高吞吐
- **低频存储 (STANDARD_IA)** - 较低的存储费用，但有最小存储时间和数据取回费用
- **智能分层存储 (INTELLIGENT_TIERING)** - 根据访问频率自动转换存储层级
- **归档存储 (ARCHIVE)** - 极低的存储费用，数据取回需要解冻
- **深度归档存储 (DEEP_ARCHIVE)** - 最低的存储费用，适合长期保存

存储类型会在 `GetObjectInfo` 返回的 `StorageClass` 字段中体现。

## 常见问题

### Q: 如何获取腾讯云密钥？

A: 登录 [腾讯云控制台](https://console.cloud.tencent.com/)，进入 [访问管理 - API密钥管理](https://console.cloud.tencent.com/cam/capi) 创建或查看密钥。建议使用子账号的密钥而不是主账号的。

### Q: Bucket 名称为什么要带 APPID？

A: 这是腾讯云 COS 的命名规范。创建 Bucket 时，系统会自动在名称后面拼接 APPID。在配置中也需要使用完整的 Bucket 名称。

### Q: 如何查看我的 APPID？

A: 登录腾讯云控制台，进入 [账号信息](https://console.cloud.tencent.com/developer)，在账号信息页面可以看到 APPID。

### Q: 为什么上传失败？

A: 常见原因：
1. SecretId 或 SecretKey 错误
2. Bucket 名称不完整（缺少 APPID）
3. Region 配置错误
4. 权限不足（CAM 策略未授予相应权限）
5. 网络问题
6. 账户欠费

### Q: 如何设置对象的访问权限？

A: 腾讯云 COS 的访问权限主要通过以下方式控制：
1. Bucket 策略（推荐）
2. ACL（访问控制列表）
3. 使用 `GetSignedURL` 生成临时访问链接

对于私有对象的临时分享，推荐使用签名URL。

### Q: 支持CDN加速吗？

A: 支持。可以在腾讯云控制台为 Bucket 启用 CDN 加速，然后在配置中设置 CDN 域名：

```go
config.Endpoint = "cdn.example.com" // CDN加速域名
```

### Q: 如何优化大文件上传？

A: 建议：
1. 使用分片上传（需要自行实现）
2. 设置合理的超时时间
3. 实现断点续传
4. 使用内网上传（如果服务器在腾讯云）

### Q: 内网访问如何配置？

A: 如果您的应用部署在腾讯云 CVM 上，可以使用内网域名节省流量费用。腾讯云会自动识别并使用内网访问，无需特殊配置。

## 限制说明

- 单个对象大小限制：最大 5TB
- 批量删除：单次最多删除 1000 个对象
- 列表查询：单次最多返回 1000 个对象
- 对象命名：UTF-8 编码，1-850 字节
- 预签名URL有效期：最长7天

详细限制请参考 [腾讯云 COS 使用限制](https://cloud.tencent.com/document/product/436/14518)。

## 费用说明

腾讯云 COS 费用包括：

1. **存储费用** - 按存储类型和存储量计费
2. **流量费用** - 外网下行流量、CDN 回源流量
3. **请求费用** - API 请求次数
4. **数据取回费用** - 低频存储、归档存储的数据取回

**节省费用建议：**
- 内网访问免流量费（CVM 与 COS 同地域）
- 选择合适的存储类型
- 启用 CDN 加速
- 定期清理不需要的对象
- 使用生命周期管理自动转换存储类型

详细价格请参考 [腾讯云 COS 价格](https://buy.cloud.tencent.com/price/cos)。

## 安全建议

1. **不要在代码中硬编码密钥**
   ```go
   // 不推荐
   config.AccessKeyID = "AKIDBRVYgq3..."

   // 推荐：从环境变量读取
   config.AccessKeyID = os.Getenv("COS_SECRET_ID")
   config.AccessKeySecret = os.Getenv("COS_SECRET_KEY")
   ```

2. **使用子账号而非主账号**
    - 创建专门的子账号
    - 通过 CAM 只授予必要的 COS 权限
    - 定期轮换密钥

3. **使用 HTTPS**
   ```go
   config.UseSSL = true // 启用 HTTPS
   ```

4. **设置 Bucket 策略**
    - 根据业务需求设置最小权限
    - 对敏感数据启用服务端加密
    - 启用版本控制防止误删

5. **防盗链**
    - 在控制台设置 Referer 白名单
    - 或使用签名URL限制访问

## 性能优化

1. **复用客户端**
   ```go
   // 好的做法：创建一次，全局复用
   var globalClient storage.Storage

   func init() {
       globalClient, _ = storage.New(config)
   }
   ```

2. **并发上传**
   ```go
   var wg sync.WaitGroup
   semaphore := make(chan struct{}, 10) // 限制并发数为10

   for _, file := range files {
       wg.Add(1)
       semaphore <- struct{}{}

       go func(f string) {
           defer wg.Done()
           defer func() { <-semaphore }()

           // 上传文件
           client.PutObject(ctx, f, ...)
       }(file)
   }

   wg.Wait()
   ```

3. **批量操作**
   ```go
   // 使用批量删除而不是循环单个删除
   client.DeleteObjects(ctx, keys) // 推荐
   ```

## 相关链接

- [腾讯云 COS 控制台](https://console.cloud.tencent.com/cos)
- [腾讯云 COS 文档](https://cloud.tencent.com/document/product/436)
- [腾讯云 COS Go SDK](https://cloud.tencent.com/document/product/436/31215)
- [github.com/lianglong/storage](https://github.com/lianglong/storage) - 统一存储接口
- [驱动开发指南](https://github.com/lianglong/storage/blob/main/DRIVER_DEVELOPMENT.md)

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 贡献

欢迎提交 Issue 和 Pull Request！
