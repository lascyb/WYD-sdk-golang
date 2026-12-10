package wyd

import (
	"encoding/base64"
	"testing"
)

// 官方接入示例中的 AES 密钥（Base64）。
const exampleAESPwd = "x/QkOLAsrVfuVCYZ8SX/Wg=="

func TestDecodeAESKey(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(key) != 16 {
		t.Fatalf("key len = %d", len(key))
	}
	if _, err := decodeAESKey("not-base64!!!"); err == nil {
		t.Fatal("expected error")
	}
	short := base64.StdEncoding.EncodeToString([]byte("short"))
	if _, err := decodeAESKey(short); err == nil {
		t.Fatal("expected short key error")
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	plain := `{"pageNo":1,"pageSize":10}`
	cipher, err := encryptBody(plain, key)
	if err != nil {
		t.Fatal(err)
	}
	if cipher == "" || cipher == plain {
		t.Fatalf("unexpected cipher %q", cipher)
	}
	got, err := decryptBody(cipher, key)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("got %q want %q", got, plain)
	}
}

func TestEncryptEmptyObject(t *testing.T) {
	key, err := decodeAESKey(exampleAESPwd)
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := encryptBody("{}", key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decryptBody(cipher, key)
	if err != nil {
		t.Fatal(err)
	}
	if got != "{}" {
		t.Fatalf("got %q", got)
	}
}

func TestPKCS7UnpadInvalid(t *testing.T) {
	if _, err := pkcs7Unpad(nil, 16); err == nil {
		t.Fatal("expected error")
	}
	if _, err := pkcs7Unpad([]byte{1, 2, 3}, 16); err == nil {
		t.Fatal("expected error")
	}
}

func TestNewUUIDFormat(t *testing.T) {
	u := newUUID()
	if len(u) != 36 {
		t.Fatalf("uuid = %q len=%d", u, len(u))
	}
	if u[8] != '-' || u[13] != '-' || u[18] != '-' || u[23] != '-' {
		t.Fatalf("uuid format = %q", u)
	}
}
