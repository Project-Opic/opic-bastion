package k8s

import (
	"strings"
	"testing"
)

func TestFernetRoundtripAndLegacyFallback(t *testing.T) {
	current, err := NewSecretCipher("current-secret", "legacy-secret")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := NewSecretCipher("legacy-secret", "")
	if err != nil {
		t.Fatal(err)
	}
	oldToken, err := legacy.Encrypt("legacy payload")
	if err != nil {
		t.Fatal(err)
	}
	if got := current.Decrypt(oldToken); got != "legacy payload" {
		t.Fatalf("旧 key 密文应能解密，得到 %q", got)
	}
	newToken, err := current.Encrypt("current payload")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(newToken, "gAAAAA") || !strings.HasSuffix(newToken, "=") {
		t.Fatalf("Fernet token 形状不对: %q", newToken)
	}
	if got := current.Decrypt(newToken); got != "current payload" {
		t.Fatalf("roundtrip 失败: %q", got)
	}
	// 幽灵密文：参照实现静默返回空串，不报错（C001）。
	if got := current.Decrypt("not-a-valid-ciphertext"); got != "" {
		t.Fatalf("坏密文应静默降级为空串，得到 %q", got)
	}
}

func TestFernetRejectsEmptyKey(t *testing.T) {
	if _, err := NewSecretCipher("", ""); err == nil {
		t.Fatal("空密钥应报错，与 Python ValueError 对齐")
	}
}
