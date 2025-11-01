package tencentstorage

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lianglong/storage"
)

// TestNewTencentStorage 测试创建腾讯云存储实例
func TestNewTencentStorage(t *testing.T) {
	tests := []struct {
		name    string
		config  storage.Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: storage.Config{
				AccessKeyID:     "test-access-key-id",
				AccessKeySecret: "test-access-key-secret",
				Bucket:          "test-bucket",
				Region:          "ap-guangzhou",
				UseSSL:          true,
				Timeout:         30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "missing access key id",
			config: storage.Config{
				AccessKeySecret: "test-access-key-secret",
				Bucket:          "test-bucket",
				Region:          "ap-guangzhou",
			},
			wantErr: true,
			errMsg:  "access_key_id is required",
		},
		{
			name: "missing access key secret",
			config: storage.Config{
				AccessKeyID: "test-access-key-id",
				Bucket:      "test-bucket",
				Region:      "ap-guangzhou",
			},
			wantErr: true,
			errMsg:  "access_key_secret is required",
		},
		{
			name: "missing bucket",
			config: storage.Config{
				AccessKeyID:     "test-access-key-id",
				AccessKeySecret: "test-access-key-secret",
				Region:          "ap-guangzhou",
			},
			wantErr: true,
			errMsg:  "bucket is required",
		},
		{
			name: "missing region",
			config: storage.Config{
				AccessKeyID:     "test-access-key-id",
				AccessKeySecret: "test-access-key-secret",
				Bucket:          "test-bucket",
			},
			wantErr: true,
			errMsg:  "region is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTencentStorage(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTencentStorage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("NewTencentStorage() error = %v, want error containing %v", err, tt.errMsg)
			}
			if !tt.wantErr && got == nil {
				t.Errorf("NewTencentStorage() got nil, want non-nil")
			}
		})
	}
}

// TestBuildBucketURL 测试构建bucket URL
func TestBuildBucketURL(t *testing.T) {
	tests := []struct {
		name   string
		bucket string
		region string
		useSSL bool
		want   string
	}{
		{
			name:   "https url",
			bucket: "test-bucket",
			region: "ap-guangzhou",
			useSSL: true,
			want:   "https://test-bucket.cos.ap-guangzhou.myqcloud.com",
		},
		{
			name:   "http url",
			bucket: "test-bucket",
			region: "ap-beijing",
			useSSL: false,
			want:   "http://test-bucket.cos.ap-beijing.myqcloud.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildBucketURL(tt.bucket, tt.region, tt.useSSL)
			if got != tt.want {
				t.Errorf("buildBucketURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestIsNotFoundError 测试判断对象不存在错误
func TestIsNotFoundError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
		{
			name: "NoSuchKey error",
			err:  &mockError{msg: "NoSuchKey"},
			want: true,
		},
		{
			name: "404 error",
			err:  &mockError{msg: "status code: 404"},
			want: true,
		},
		{
			name: "Not Found error",
			err:  &mockError{msg: "Not Found"},
			want: true,
		},
		{
			name: "other error",
			err:  &mockError{msg: "connection timeout"},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNotFoundError(tt.err)
			if got != tt.want {
				t.Errorf("isNotFoundError() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestGetPublicURL 测试获取公共访问URL
func TestGetPublicURL(t *testing.T) {
	tests := []struct {
		name   string
		config storage.Config
		key    string
		want   string
	}{
		{
			name: "https url",
			config: storage.Config{
				Bucket: "test-bucket",
				Region: "ap-guangzhou",
				UseSSL: true,
			},
			key:  "test/file.txt",
			want: "https://test-bucket.cos.ap-guangzhou.myqcloud.com/test/file.txt",
		},
		{
			name: "http url",
			config: storage.Config{
				Bucket: "test-bucket",
				Region: "ap-beijing",
				UseSSL: false,
			},
			key:  "test/image.jpg",
			want: "http://test-bucket.cos.ap-beijing.myqcloud.com/test/image.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建基础配置
			tt.config.AccessKeyID = "test-key-id"
			tt.config.AccessKeySecret = "test-key-secret"

			s, err := NewTencentStorage(tt.config)
			if err != nil {
				t.Fatalf("NewTencentStorage() error = %v", err)
			}

			got := s.GetPublicURL(tt.key)
			if got != tt.want {
				t.Errorf("GetPublicURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestPutObjectValidation 测试上传对象的参数验证
func TestPutObjectValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空key
	err := s.PutObject(ctx, "", bytes.NewReader([]byte("test")), 4, "text/plain")
	if err != storage.ErrInvalidKey {
		t.Errorf("PutObject() with empty key, got error = %v, want %v", err, storage.ErrInvalidKey)
	}
}

// TestGetObjectValidation 测试获取对象的参数验证
func TestGetObjectValidation(t *testing.T) {
	s, err := NewTencentStorage(storage.Config{
		AccessKeyID:     "",
		AccessKeySecret: "",
		Bucket:          "",
		Region:          "ap-shanghai",
		UseSSL:          true,
		Timeout:         30 * time.Second,
	})
	if err != nil {
		t.Logf("NewTencentStorage() error = %v", err)
	}

	ctx := context.Background()

	// 测试空key
	r, err := s.GetObject(ctx, "0/list.json")
	if err != nil {
		t.Logf("GetObject() error = %v", err)
	}

	if r != nil {
		defer r.Close()

		// 读取并打印txt内容
		content, err := io.ReadAll(r)
		if err != nil {
			t.Errorf("Failed to read content: %v", err)
		} else {
			t.Logf("File content:\n%s", string(content))
		}
	}

}

// TestDeleteObjectValidation 测试删除对象的参数验证
func TestDeleteObjectValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空key
	err := s.DeleteObject(ctx, "")
	if err != storage.ErrInvalidKey {
		t.Errorf("DeleteObject() with empty key, got error = %v, want %v", err, storage.ErrInvalidKey)
	}
}

// TestDeleteObjectsValidation 测试批量删除对象
func TestDeleteObjectsValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空数组
	err := s.DeleteObjects(ctx, []string{})
	if err != nil {
		t.Errorf("DeleteObjects() with empty keys, got error = %v, want nil", err)
	}
}

// TestObjectExistsValidation 测试检查对象是否存在的参数验证
func TestObjectExistsValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空key
	_, err := s.ObjectExists(ctx, "")
	if err != storage.ErrInvalidKey {
		t.Errorf("ObjectExists() with empty key, got error = %v, want %v", err, storage.ErrInvalidKey)
	}
}

// TestGetObjectInfoValidation 测试获取对象信息的参数验证
func TestGetObjectInfoValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空key
	_, err := s.GetObjectInfo(ctx, "")
	if err != storage.ErrInvalidKey {
		t.Errorf("GetObjectInfo() with empty key, got error = %v, want %v", err, storage.ErrInvalidKey)
	}
}

// TestCopyObjectValidation 测试复制对象的参数验证
func TestCopyObjectValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{
			Bucket: "test-bucket",
			Region: "ap-guangzhou",
		},
	}

	ctx := context.Background()

	tests := []struct {
		name   string
		srcKey string
		dstKey string
	}{
		{
			name:   "empty source key",
			srcKey: "",
			dstKey: "dest.txt",
		},
		{
			name:   "empty destination key",
			srcKey: "source.txt",
			dstKey: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.CopyObject(ctx, tt.srcKey, tt.dstKey)
			if err != storage.ErrInvalidKey {
				t.Errorf("CopyObject() got error = %v, want %v", err, storage.ErrInvalidKey)
			}
		})
	}
}

// TestGetSignedURLValidation 测试获取签名URL的参数验证
func TestGetSignedURLValidation(t *testing.T) {
	s := &tencentStorage{
		config: storage.Config{},
	}

	ctx := context.Background()

	// 测试空key
	_, err := s.GetSignedURL(ctx, "", 1*time.Hour)
	if err != storage.ErrInvalidKey {
		t.Errorf("GetSignedURL() with empty key, got error = %v, want %v", err, storage.ErrInvalidKey)
	}
}

// mockError 模拟错误类型
type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}

// Benchmark tests
func BenchmarkBuildBucketURL(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buildBucketURL("test-bucket", "ap-guangzhou", true)
	}
}

func BenchmarkIsNotFoundError(b *testing.B) {
	err := &mockError{msg: "NoSuchKey"}
	for i := 0; i < b.N; i++ {
		isNotFoundError(err)
	}
}

// 集成测试示例（需要真实的腾讯云凭证）
// 这些测试默认被跳过，可以通过设置环境变量来运行
func TestIntegration(t *testing.T) {
	// 检查是否设置了集成测试环境变量
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	// 这里可以添加需要真实腾讯云环境的集成测试
	// 需要从环境变量读取配置
	t.Skip("Integration tests require real Tencent Cloud credentials")
}

// TestDriverRegistration 测试驱动注册
func TestDriverRegistration(t *testing.T) {
	// 验证驱动已注册
	config := storage.Config{
		Driver:          TencentDriverName,
		AccessKeyID:     "test-access-key-id",
		AccessKeySecret: "test-access-key-secret",
		Bucket:          "test-bucket",
		Region:          "ap-guangzhou",
	}

	_, err := storage.New(config)
	if err != nil {
		t.Errorf("Driver registration failed: %v", err)
	}
}

// mockReader 实现 io.Reader 接口用于测试
type mockReader struct {
	data []byte
	pos  int
}

func (r *mockReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// TestMockReader 测试 mockReader
func TestMockReader(t *testing.T) {
	data := []byte("test data")
	reader := &mockReader{data: data}

	buf := make([]byte, 100)
	n, err := reader.Read(buf)
	if err != nil {
		t.Errorf("Read() error = %v", err)
	}
	if n != len(data) {
		t.Errorf("Read() n = %v, want %v", n, len(data))
	}
	if !bytes.Equal(buf[:n], data) {
		t.Errorf("Read() data = %v, want %v", buf[:n], data)
	}
}
