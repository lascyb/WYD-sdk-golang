package wyd

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential appId 或 appSecret 为空。
	ErrMissingCredential = errors.New("wyd: appId and appSecret are required")
	// ErrMissingSource 未配置请求方渠道名称 source。
	ErrMissingSource = errors.New("wyd: source is required")
	// ErrInvalidSecret appSecret 无法 Base64 解码为有效 AES-128 密钥。
	ErrInvalidSecret = errors.New("wyd: appSecret is not a valid AES-128 key")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wyd: http status %d: %s", e.StatusCode, e.Body)
}

// BizError 业务应答失败（code != "200"）。
type BizError struct {
	Code string
	Msg  string
	Body []byte
}

func (e *BizError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("wyd: biz code %s: %s", e.Code, e.Msg)
	}
	return fmt.Sprintf("wyd: biz error: %s", e.Msg)
}
