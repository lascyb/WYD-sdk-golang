package wyd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// envelopeReq 同步接口公共请求参数。
type envelopeReq struct {
	AppID          string `json:"appId"`
	UniqueNo       string `json:"uniqueNo"`
	TimezoneOffset int    `json:"timezoneOffset"`
	Timestamp      int64  `json:"timestamp"`
	Source         string `json:"source"`
	Body           string `json:"body"`
}

// envelopeResp 同步接口公共响应。data 在成功时为 AES 密文字符串。
type envelopeResp struct {
	Code          flexString `json:"code"`
	Msg           string     `json:"msg"`
	Data          string     `json:"data"`
	OperationTime int64      `json:"operationTime"`
}

// flexString 兼容文档里 code 为字符串或数字的情况。
type flexString string

func (s *flexString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		*s = ""
		return nil
	}
	if b[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*s = flexString(v)
		return nil
	}
	*s = flexString(b)
	return nil
}

// Do 调用接口。path 为 API 文档中的路径，如 /oms/openapi/common/v1/getAllWarehouseByCustomer。
//
// req 为 []byte、string 或 json.RawMessage 时原样作为业务 body，其他类型经 json.Marshal 编码。
// 业务 body 会 AES 加密后放入公共信封；成功时把解密后的 data JSON 解码到 resp（resp 可为 nil）。
func (c *Client) Do(ctx context.Context, path string, req, resp any) error {
	body, err := marshalBody(req)
	if err != nil {
		return err
	}
	raw, err := c.DoRaw(ctx, path, body)
	if err != nil {
		return err
	}
	if resp == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, resp); err != nil {
		return fmt.Errorf("wyd: decode response data: %w", err)
	}
	return nil
}

// DoRaw 以原始业务 JSON body 调用接口，返回解密后的 data 字节；无 data 时返回 nil。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error) {
	c.mu.RLock()
	appID := c.appID
	aesKey := c.aesKey
	source := c.source
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	now := c.now
	newUnique := c.newUnique
	c.mu.RUnlock()

	if source == "" {
		return nil, ErrMissingSource
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if body == nil {
		body = []byte("{}")
	}

	cipherBody, err := encryptBody(string(body), aesKey)
	if err != nil {
		return nil, err
	}
	env := envelopeReq{
		AppID:          appID,
		UniqueNo:       newUnique(),
		TimezoneOffset: TimezoneOffset,
		Timestamp:      now().UnixMilli(),
		Source:         source,
		Body:           cipherBody,
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("wyd: encode envelope: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("wyd: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", userAgent)

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("wyd: send request: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("wyd: read response: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
	}

	var er envelopeResp
	if err := json.Unmarshal(raw, &er); err != nil {
		return nil, fmt.Errorf("wyd: decode envelope: %w", err)
	}
	if string(er.Code) != "200" {
		return nil, &BizError{Code: string(er.Code), Msg: er.Msg, Body: raw}
	}
	if er.Data == "" {
		return nil, nil
	}
	plain, err := decryptBody(er.Data, aesKey)
	if err != nil {
		return nil, err
	}
	return []byte(plain), nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return []byte("{}"), nil
	case []byte:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case json.RawMessage:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case string:
		if v == "" {
			return []byte("{}"), nil
		}
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("wyd: encode request: %w", err)
	}
	return b, nil
}
