// Package wyd 是无忧达 OMS OpenAPI 的 Go 基础 SDK。
//
// 协议参考：https://oms-openapi.wydgroup.com/oms/openapi/zh-cn/index.html
package wyd

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 生产环境。
	BaseURLProd = "https://oms-openapi.wydgroup.com"
	// BaseURLTest 测试环境。
	BaseURLTest = "https://oms-openapi-test.wydgroup.com"

	// TimezoneOffset 文档要求国内时间 GMT+8，目前仅支持 8。
	TimezoneOffset = 8

	defaultUserAgent = "wyd-sdk-golang"
	defaultTimeout   = 30 * time.Second
)

// Client 无忧达 OMS OpenAPI 客户端，可并发使用。
type Client struct {
	mu sync.RWMutex

	appID      string
	appSecret  string // 原始 Base64 字符串，加解密时再解码
	aesKey     []byte // Base64 解码后的 16 字节密钥
	source     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
	now        func() time.Time
	newUnique  func() string
}

// NewClient 创建客户端。appID、appSecret 见 OMS 个人中心。
//
// source 用 WithSource 配置（拼音首字母大写渠道名）；调用 Do/DoRaw 前必须有值。
func NewClient(appID, appSecret string, opts ...Option) (*Client, error) {
	if appID == "" || appSecret == "" {
		return nil, ErrMissingCredential
	}
	key, err := decodeAESKey(appSecret)
	if err != nil {
		return nil, err
	}
	c := &Client{
		appID:      appID,
		appSecret:  appSecret,
		aesKey:     key,
		baseURL:    BaseURLProd,
		httpClient: &http.Client{Timeout: defaultTimeout},
		userAgent:  defaultUserAgent,
		now:        time.Now,
		newUnique:  newUUID,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("wyd: base url is empty")
	}
	return c, nil
}
