package tencentstorage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lianglong/storage"
	"github.com/tencentyun/cos-go-sdk-v5"
)

const (
	TencentDriverName = "tencent"
)

// tencentStorage 腾讯云COS存储实现
type tencentStorage struct {
	client *cos.Client
	config storage.Config
}

func init() {
	storage.Register(TencentDriverName, NewTencentStorage)
}

// NewTencentStorage 创建腾讯云COS存储实例
func NewTencentStorage(config storage.Config) (storage.Storage, error) {
	// 验证必需参数
	if config.AccessKeyID == "" {
		return nil, fmt.Errorf("tencent storage: access_key_id is required")
	}
	if config.AccessKeySecret == "" {
		return nil, fmt.Errorf("tencent storage: access_key_secret is required")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("tencent storage: bucket is required")
	}
	if config.Region == "" {
		return nil, fmt.Errorf("tencent storage: region is required")
	}

	// 构建bucket URL
	bucketURL := buildBucketURL(config.Bucket, config.Region, config.UseSSL)

	u, err := url.Parse(bucketURL)
	if err != nil {
		return nil, fmt.Errorf("tencent storage: invalid bucket url: %w", err)
	}

	// 构建BaseURL
	baseURL := &cos.BaseURL{BucketURL: u}

	// 创建HTTP客户端
	httpClient := &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.AccessKeyID,
			SecretKey: config.AccessKeySecret,
		},
	}

	// 设置超时
	if config.Timeout > 0 {
		httpClient.Timeout = config.Timeout
	}

	// 创建COS客户端
	client := cos.NewClient(baseURL, httpClient)

	return &tencentStorage{
		client: client,
		config: config,
	}, nil
}

// buildBucketURL 构建bucket URL
func buildBucketURL(bucket, region string, useSSL bool) string {
	protocol := "http"
	if useSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s.cos.%s.myqcloud.com", protocol, bucket, region)
}

// PutObject 上传对象
func (s *tencentStorage) PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	if key == "" {
		return storage.ErrInvalidKey
	}

	// 构建选项
	opt := &cos.ObjectPutOptions{}
	if contentType != "" {
		opt.ObjectPutHeaderOptions = &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
		}
	}

	// 上传对象
	_, err := s.client.Object.Put(ctx, key, reader, opt)
	if err != nil {
		return fmt.Errorf("tencent storage: put object failed: %w", err)
	}

	return nil
}

// GetObject 获取对象
func (s *tencentStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	if key == "" {
		return nil, storage.ErrInvalidKey
	}

	resp, err := s.client.Object.Get(ctx, key, nil)
	if err != nil {
		if isNotFoundError(err) {
			return nil, storage.ErrObjectNotFound
		}
		return nil, fmt.Errorf("tencent storage: get object failed: %w", err)
	}

	return resp.Body, nil
}

// DeleteObject 删除对象
func (s *tencentStorage) DeleteObject(ctx context.Context, key string) error {
	if key == "" {
		return storage.ErrInvalidKey
	}

	_, err := s.client.Object.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("tencent storage: delete object failed: %w", err)
	}

	return nil
}

// DeleteObjects 批量删除对象
func (s *tencentStorage) DeleteObjects(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	// 构建删除对象列表
	objects := make([]cos.Object, 0, len(keys))
	for _, key := range keys {
		objects = append(objects, cos.Object{Key: key})
	}

	opt := &cos.ObjectDeleteMultiOptions{
		Objects: objects,
		Quiet:   true, // 静默模式，只返回错误的对象
	}

	// 批量删除
	_, _, err := s.client.Object.DeleteMulti(ctx, opt)
	if err != nil {
		return fmt.Errorf("tencent storage: delete objects failed: %w", err)
	}

	return nil
}

// ObjectExists 检查对象是否存在
func (s *tencentStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, storage.ErrInvalidKey
	}

	// 使用HEAD请求检查对象是否存在
	_, err := s.client.Object.Head(ctx, key, nil)
	if err != nil {
		if isNotFoundError(err) {
			return false, nil
		}
		return false, fmt.Errorf("tencent storage: check object exists failed: %w", err)
	}

	return true, nil
}

// GetObjectInfo 获取对象信息
func (s *tencentStorage) GetObjectInfo(ctx context.Context, key string) (*storage.ObjectInfo, error) {
	if key == "" {
		return nil, storage.ErrInvalidKey
	}

	resp, err := s.client.Object.Head(ctx, key, nil)
	if err != nil {
		if isNotFoundError(err) {
			return nil, storage.ErrObjectNotFound
		}
		return nil, fmt.Errorf("tencent storage: get object info failed: %w", err)
	}

	// 解析大小
	var size int64
	if contentLength := resp.Header.Get("Content-Length"); contentLength != "" {
		fmt.Sscanf(contentLength, "%d", &size)
	}

	// 解析最后修改时间
	var lastModified time.Time
	if lastModifiedStr := resp.Header.Get("Last-Modified"); lastModifiedStr != "" {
		lastModified, _ = time.Parse(time.RFC1123, lastModifiedStr)
	}

	info := &storage.ObjectInfo{
		Key:          key,
		Size:         size,
		ContentType:  resp.Header.Get("Content-Type"),
		LastModified: lastModified,
		ETag:         strings.Trim(resp.Header.Get("ETag"), "\""),
		StorageClass: resp.Header.Get("X-Cos-Storage-Class"),
		Metadata:     make(map[string]string),
	}

	// 提取自定义元数据
	for k, v := range resp.Header {
		if strings.HasPrefix(k, "X-Cos-Meta-") {
			metaKey := strings.TrimPrefix(k, "X-Cos-Meta-")
			if len(v) > 0 {
				info.Metadata[metaKey] = v[0]
			}
		}
	}

	return info, nil
}

// ListObjects 列出对象
func (s *tencentStorage) ListObjects(ctx context.Context, prefix, marker string, maxKeys int) (*storage.ObjectList, error) {
	// 构建选项
	opt := &cos.BucketGetOptions{
		Prefix: prefix,
		Marker: marker,
	}

	if maxKeys > 0 {
		opt.MaxKeys = maxKeys
	}

	// 列出对象
	result, _, err := s.client.Bucket.Get(ctx, opt)
	if err != nil {
		return nil, fmt.Errorf("tencent storage: list objects failed: %w", err)
	}

	// 转换结果
	list := &storage.ObjectList{
		Objects:     make([]*storage.ObjectInfo, 0, len(result.Contents)),
		Prefixes:    result.CommonPrefixes,
		IsTruncated: result.IsTruncated,
		NextMarker:  result.NextMarker,
	}

	for _, obj := range result.Contents {
		// 解析最后修改时间
		lastModified, _ := time.Parse(time.RFC3339, obj.LastModified)

		info := &storage.ObjectInfo{
			Key:          obj.Key,
			Size:         int64(obj.Size),
			LastModified: lastModified,
			ETag:         strings.Trim(obj.ETag, "\""),
			StorageClass: obj.StorageClass,
		}
		list.Objects = append(list.Objects, info)
	}

	return list, nil
}

// CopyObject 复制对象
func (s *tencentStorage) CopyObject(ctx context.Context, srcKey, dstKey string) error {
	if srcKey == "" || dstKey == "" {
		return storage.ErrInvalidKey
	}

	// 构建源对象URL
	sourceURL := fmt.Sprintf("%s.cos.%s.myqcloud.com/%s",
		s.config.Bucket, s.config.Region, srcKey)

	// 复制对象
	_, _, err := s.client.Object.Copy(ctx, dstKey, sourceURL, nil)
	if err != nil {
		if isNotFoundError(err) {
			return storage.ErrObjectNotFound
		}
		return fmt.Errorf("tencent storage: copy object failed: %w", err)
	}

	return nil
}

// GetSignedURL 获取签名URL
func (s *tencentStorage) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if key == "" {
		return "", storage.ErrInvalidKey
	}

	// 生成预签名URL
	presignedURL, err := s.client.Object.GetPresignedURL(ctx, http.MethodGet, key,
		s.config.AccessKeyID, s.config.AccessKeySecret, expires, nil)
	if err != nil {
		return "", fmt.Errorf("tencent storage: generate signed url failed: %w", err)
	}

	return presignedURL.String(), nil
}

// GetPublicURL 获取公共访问URL
func (s *tencentStorage) GetPublicURL(key string) string {
	protocol := "http"
	if s.config.UseSSL {
		protocol = "https"
	}

	// 腾讯云COS公共URL格式
	return fmt.Sprintf("%s://%s.cos.%s.myqcloud.com/%s",
		protocol, s.config.Bucket, s.config.Region, key)
}

// isNotFoundError 判断是否为对象不存在错误
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return strings.Contains(errMsg, "NoSuchKey") ||
		strings.Contains(errMsg, "404") ||
		strings.Contains(errMsg, "Not Found")
}
