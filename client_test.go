package wyd

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient("", "s"); !errors.Is(err, ErrMissingCredential) {
		t.Fatalf("empty appId: err = %v", err)
	}
	if _, err := NewClient("id", ""); !errors.Is(err, ErrMissingCredential) {
		t.Fatalf("empty appSecret: err = %v", err)
	}
	if _, err := NewClient("id", "not-valid-base64!!!"); !errors.Is(err, ErrInvalidSecret) {
		t.Fatalf("bad secret: err = %v", err)
	}
}

func TestNewClientDefaults(t *testing.T) {
	c, err := NewClient("id", exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	if c.baseURL != BaseURLProd || c.userAgent != defaultUserAgent {
		t.Fatalf("unexpected defaults: baseURL=%s ua=%s", c.baseURL, c.userAgent)
	}
	if c.httpClient.Timeout != 30*time.Second {
		t.Fatalf("timeout = %v", c.httpClient.Timeout)
	}
	if len(c.aesKey) != 16 {
		t.Fatalf("aesKey len = %d", len(c.aesKey))
	}

	hc := &http.Client{}
	c, err = NewClient("id", exampleAESPwd,
		WithHTTPClient(hc),
		WithTimeout(time.Second),
		WithBaseURL(BaseURLTest+"/"),
		WithSource("TEST"),
		WithUserAgent("ua-test"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if hc.Timeout != 0 || c.httpClient.Timeout != time.Second {
		t.Fatalf("WithTimeout must not mutate caller's client")
	}
	if c.baseURL != BaseURLTest {
		t.Fatalf("baseURL = %s", c.baseURL)
	}
	if c.source != "TEST" || c.userAgent != "ua-test" {
		t.Fatalf("source/ua = %q %q", c.source, c.userAgent)
	}
}
