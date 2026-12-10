package wyd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type captured struct {
	method string
	path   string
	header http.Header
	body   string
}

func newTestServer(t *testing.T, status int, resp string, got *captured) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got.method, got.path, got.header, got.body = r.Method, r.URL.Path, r.Header, string(b)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c, err := NewClient("API_Test", exampleAESPwd,
		WithBaseURL(baseURL),
		WithSource("TESTSRC"),
	)
	if err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return time.UnixMilli(1673512174419) }
	c.newUnique = func() string { return "37f55f1f-c0ae-45d1-a8e1-3f00f8f29bc0" }
	return c
}

func TestDoRequiresSource(t *testing.T) {
	c, err := NewClient("API_Test", exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Do(context.Background(), "/oms/openapi/common/v1/getAllWarehouseByCustomer", nil, nil); !errors.Is(err, ErrMissingSource) {
		t.Fatalf("err = %v", err)
	}
}

func TestDoEncryptsEnvelopeAndDecryptsData(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	dataPlain := `{"wrapperList":[{"warehouseCode":"DUS","warehouseName":"DUS","countryCode":"DE","isInUse":"0"}]}`
	dataCipher, err := encryptBody(dataPlain, key)
	if err != nil {
		t.Fatal(err)
	}
	var got captured
	srv := newTestServer(t, 200, `{"code":"200","msg":"成功","data":"`+dataCipher+`","operationTime":1}`, &got)
	c := testClient(t, srv.URL)

	var resp struct {
		WrapperList []struct {
			WarehouseCode string `json:"warehouseCode"`
			WarehouseName string `json:"warehouseName"`
		} `json:"wrapperList"`
	}
	if err := c.Do(context.Background(), "/oms/openapi/common/v1/getAllWarehouseByCustomer", map[string]any{}, &resp); err != nil {
		t.Fatal(err)
	}
	if got.method != http.MethodPost || got.path != "/oms/openapi/common/v1/getAllWarehouseByCustomer" {
		t.Fatalf("request = %s %s", got.method, got.path)
	}
	if got.header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type = %q", got.header.Get("Content-Type"))
	}
	var env envelopeReq
	if err := json.Unmarshal([]byte(got.body), &env); err != nil {
		t.Fatal(err)
	}
	if env.AppID != "API_Test" || env.Source != "TESTSRC" || env.TimezoneOffset != 8 || env.Timestamp != 1673512174419 {
		t.Fatalf("envelope = %+v", env)
	}
	if env.UniqueNo != "37f55f1f-c0ae-45d1-a8e1-3f00f8f29bc0" {
		t.Fatalf("uniqueNo = %s", env.UniqueNo)
	}
	plain, err := decryptBody(env.Body, key)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "{}" {
		t.Fatalf("decrypted request body = %q", plain)
	}
	if len(resp.WrapperList) != 1 || resp.WrapperList[0].WarehouseCode != "DUS" {
		t.Fatalf("resp = %+v", resp)
	}
}

func TestDoBizError(t *testing.T) {
	var got captured
	srv := newTestServer(t, 200, `{"code":"oxoms3000001","msg":"参数解析失败","operationTime":1}`, &got)
	c := testClient(t, srv.URL)
	err := c.Do(context.Background(), "/x", nil, nil)
	var be *BizError
	if !errors.As(err, &be) || be.Code != "oxoms3000001" {
		t.Fatalf("err = %v", err)
	}
}

func TestDoHTTPError(t *testing.T) {
	var got captured
	srv := newTestServer(t, 500, `oops`, &got)
	c := testClient(t, srv.URL)
	err := c.Do(context.Background(), "/x", nil, nil)
	var ae *APIError
	if !errors.As(err, &ae) || ae.StatusCode != 500 {
		t.Fatalf("err = %v", err)
	}
}

func TestDoNumericCode(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	dataCipher, err := encryptBody(`{"ok":true}`, key)
	if err != nil {
		t.Fatal(err)
	}
	var got captured
	srv := newTestServer(t, 200, `{"code":200,"msg":"成功","data":"`+dataCipher+`"}`, &got)
	c := testClient(t, srv.URL)
	var resp map[string]any
	if err := c.Do(context.Background(), "/x", nil, &resp); err != nil {
		t.Fatal(err)
	}
	if resp["ok"] != true {
		t.Fatalf("resp = %#v", resp)
	}
}

func TestDoRawNilBody(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	var got captured
	srv := newTestServer(t, 200, `{"code":"200","msg":"成功"}`, &got)
	c := testClient(t, srv.URL)
	raw, err := c.DoRaw(context.Background(), "oms/openapi/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if raw != nil {
		t.Fatalf("raw = %s", raw)
	}
	var env envelopeReq
	if err := json.Unmarshal([]byte(got.body), &env); err != nil {
		t.Fatal(err)
	}
	plain, err := decryptBody(env.Body, key)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "{}" {
		t.Fatalf("body = %q", plain)
	}
	if got.path != "/oms/openapi/x" {
		t.Fatalf("path = %s", got.path)
	}
}

func TestFlexString(t *testing.T) {
	var s flexString
	if err := json.Unmarshal([]byte(`"200"`), &s); err != nil || s != "200" {
		t.Fatalf("string: %v %q", err, s)
	}
	if err := json.Unmarshal([]byte(`200`), &s); err != nil || s != "200" {
		t.Fatalf("number: %v %q", err, s)
	}
	if err := json.Unmarshal([]byte(`null`), &s); err != nil || s != "" {
		t.Fatalf("null: %v %q", err, s)
	}
}
