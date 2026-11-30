// Package k8s —— 凭据加解密接缝。
//
// B 层事实（k8smanager@1b6a1d82 k8s_cluster/crypto.py:8-49）：kubeconfig 与证书走
// Fernet，密钥 = base64url(SHA256(secret))，签名键 = 前 16 字节、加密键 = 后 16 字节；
// 解密顺序是当前 key → LEGACY key；全部 InvalidToken 时**静默返回空串**（不报错）。
// README 说的 SM4 只用于 ops 字段与机器密码，见差异 C001。
package k8s

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"os"

	"gitcode.com/opic-ontology/opic-techbase/internal/config"
)

// SecretCipher 是可替换的加密接缝：测试注入固定 key，生产从配置派生。
type SecretCipher struct {
	keys [][32]byte // 第一个用于加密，全部按序参与解密
}

// randReader 仅供测试注入确定性随机源。
var randReader io.Reader = rand.Reader

// NewSecretCipher 派生 Fernet 密钥；current 为空时返回 error（与 Python 的 ValueError 对齐）。
func NewSecretCipher(current, legacy string) (*SecretCipher, error) {
	c := &SecretCipher{}
	for _, value := range []string{current, legacy} {
		if value == "" {
			continue
		}
		digest := sha256.Sum256([]byte(value))
		if len(c.keys) > 0 && c.keys[0] == digest {
			continue
		}
		c.keys = append(c.keys, digest)
	}
	if len(c.keys) == 0 {
		return nil, errors.New("SECRET_KEY 未配置，无法派生本地加密密钥")
	}
	return c, nil
}

// CipherFromEnv 生产装配：显式 env 优先，未配置时回落到底座 JWT secret。
// LEGACY_SECRET_KEY 必须保留：历史密文由旧 key 派生（C001）。
func CipherFromEnv() (*SecretCipher, error) {
	current := os.Getenv("K8S_SECRET_KEY")
	if current == "" {
		current = config.Config.Auth.JWTSecret
	}
	return NewSecretCipher(current, os.Getenv("K8S_LEGACY_SECRET_KEY"))
}

// Encrypt 返回 Fernet token；空值返回空串（对齐 encrypt_secret）。
func (c *SecretCipher) Encrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if len(c.keys) == 0 {
		return "", errors.New("SECRET_KEY 未配置，无法派生本地加密密钥")
	}
	key := c.keys[0]
	block, err := aes.NewCipher(key[16:])
	if err != nil {
		return "", err
	}
	token := make([]byte, 1+8+aes.BlockSize)
	token[0] = 0x80
	binary.BigEndian.PutUint64(token[1:9], uint64(unixNow()))
	iv := token[9 : 9+aes.BlockSize]
	if _, err := io.ReadFull(randReader, iv); err != nil {
		return "", err
	}
	plain := padPKCS7([]byte(value), aes.BlockSize)
	ciphertext := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, plain)
	token = append(token, ciphertext...)
	mac := hmac.New(sha256.New, key[:16])
	mac.Write(token)
	token = mac.Sum(token)
	// Fernet token 保留 '=' padding（参照实现用 urlsafe_b64encode），不能去掉。
	return base64.URLEncoding.EncodeToString(token), nil
}

// Decrypt 依次尝试全部 key，任何失败都返回空串（对齐 decrypt_secret 的静默降级）。
func (c *SecretCipher) Decrypt(token string) string {
	if token == "" {
		return ""
	}
	raw, err := base64.URLEncoding.DecodeString(token)
	if err != nil {
		raw, err = base64.RawURLEncoding.DecodeString(token)
	}
	if err != nil || len(raw) < 1+8+aes.BlockSize+aes.BlockSize+32 || raw[0] != 0x80 {
		return ""
	}
	for _, key := range c.keys {
		mac := hmac.New(sha256.New, key[:16])
		mac.Write(raw[:len(raw)-32])
		if !hmac.Equal(mac.Sum(nil), raw[len(raw)-32:]) {
			continue
		}
		block, err := aes.NewCipher(key[16:])
		if err != nil {
			return ""
		}
		iv := raw[9 : 9+aes.BlockSize]
		body := raw[9+aes.BlockSize : len(raw)-32]
		if len(body)%aes.BlockSize != 0 {
			return ""
		}
		plain := make([]byte, len(body))
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, body)
		plain, ok := unpadPKCS7(plain, aes.BlockSize)
		if !ok {
			return ""
		}
		return string(plain)
	}
	return ""
}

func padPKCS7(data []byte, blockSize int) []byte {
	n := blockSize - len(data)%blockSize
	out := make([]byte, len(data)+n)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(n)
	}
	return out
}

func unpadPKCS7(data []byte, blockSize int) ([]byte, bool) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, false
	}
	n := int(data[len(data)-1])
	if n < 1 || n > blockSize || n > len(data) {
		return nil, false
	}
	for _, b := range data[len(data)-n:] {
		if int(b) != n {
			return nil, false
		}
	}
	return data[:len(data)-n], true
}

// unixNow 是可注入的时钟接缝（Fernet token 时间戳不参与解密校验，只用于格式兼容）。
var unixNow = func() int64 { return now().Unix() }
