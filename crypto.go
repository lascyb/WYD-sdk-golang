package wyd

import (
	"crypto/aes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// decodeAESKey 将 appSecret Base64 解码为 AES-128 密钥（16 字节）。
// 与官方示例一致：Base64Decode(appSecret) 后直接作为 ECB 密钥。
func decodeAESKey(appSecret string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(appSecret)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidSecret, err)
	}
	if len(key) != aes.BlockSize {
		return nil, fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidSecret, len(key), aes.BlockSize)
	}
	return key, nil
}

// encryptBody 对业务 JSON 明文做 AES-128-ECB PKCS7，返回 Base64 密文。
func encryptBody(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("wyd: aes cipher: %w", err)
	}
	padded := pkcs7Pad([]byte(plaintext), block.BlockSize())
	dst := make([]byte, len(padded))
	ecbEncrypt(block, dst, padded)
	return base64.StdEncoding.EncodeToString(dst), nil
}

// decryptBody 解密 Base64 AES-128-ECB PKCS7 密文，返回业务 JSON 明文。
func decryptBody(ciphertext string, key []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("wyd: decode ciphertext: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("wyd: aes cipher: %w", err)
	}
	if len(raw) == 0 || len(raw)%block.BlockSize() != 0 {
		return "", fmt.Errorf("wyd: ciphertext length %d is invalid", len(raw))
	}
	dst := make([]byte, len(raw))
	ecbDecrypt(block, dst, raw)
	plain, err := pkcs7Unpad(dst, block.BlockSize())
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func ecbEncrypt(block interface{ Encrypt([]byte, []byte) }, dst, src []byte) {
	bs := aes.BlockSize
	for i := 0; i < len(src); i += bs {
		block.Encrypt(dst[i:i+bs], src[i:i+bs])
	}
}

func ecbDecrypt(block interface{ Decrypt([]byte, []byte) }, dst, src []byte) {
	bs := aes.BlockSize
	for i := 0; i < len(src); i += bs {
		block.Decrypt(dst[i:i+bs], src[i:i+bs])
	}
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	out := make([]byte, len(data)+pad)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("wyd: invalid PKCS7 padding length")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, fmt.Errorf("wyd: invalid PKCS7 padding")
	}
	for i := len(data) - pad; i < len(data); i++ {
		if data[i] != byte(pad) {
			return nil, fmt.Errorf("wyd: invalid PKCS7 padding")
		}
	}
	return data[:len(data)-pad], nil
}

// newUUID 生成 RFC 4122 版本 4 UUID，无第三方依赖。
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// 极低概率；退化到时间无关的伪值仍可发请求，服务端主要靠 uniqueNo 去重。
		return hex.EncodeToString(b[:])
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
