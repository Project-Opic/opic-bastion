package k8s

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func withFixedClock(t *testing.T) {
	t.Helper()
	old := now
	now = func() time.Time { return fixedNow }
	t.Cleanup(func() { now = old })
	t.Setenv("K8S_SECRET_KEY", "cert-test-secret")
	t.Setenv("K8S_LEGACY_SECRET_KEY", "")
}

func makeCertPEM(t *testing.T, days int, cn string) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	notAfter := fixedNow.Add(time.Duration(days) * 24 * time.Hour)
	notBefore := fixedNow.Add(-24 * time.Hour)
	if days < 0 && notAfter.Add(-24*time.Hour).Before(notBefore) {
		notBefore = notAfter.Add(-24 * time.Hour)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn},
		NotBefore: notBefore, NotAfter: notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func kubeconfigWith(caPEM, clientPEM, token string) string {
	field := func(v string) string {
		if v == "" {
			return ""
		}
		return base64.StdEncoding.EncodeToString([]byte(v))
	}
	user := "    client-certificate-data: " + field(clientPEM) + "\n    client-key-data: " + field(clientPEM) + "\n"
	if token != "" {
		user = "    token: " + token + "\n"
	}
	return "apiVersion: v1\nclusters:\n- cluster:\n    certificate-authority-data: " + field(caPEM) +
		"\n    server: https://127.0.0.1:6443\n  name: kubernetes\ncontexts:\n" +
		"- context:\n    cluster: kubernetes\n    user: admin\n  name: admin@kubernetes\n" +
		"current-context: admin@kubernetes\nkind: Config\nusers:\n- name: admin\n  user:\n" + user
}

func encrypted(t *testing.T, value string) string {
	t.Helper()
	cipher, err := CipherFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	token, err := cipher.Encrypt(value)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestExpirationsReportsEveryCertificate(t *testing.T) {
	withFixedClock(t)
	cred := &Credential{EncryptedKubeconfig: encrypted(t, kubeconfigWith(
		makeCertPEM(t, 365, "kubernetes"), makeCertPEM(t, 400, "admin"), ""))}
	got := Expirations(cred)
	if got.Status != "ok" || got.DaysLeft == nil || *got.DaysLeft != 365 {
		t.Fatalf("状态/天数不对: %+v", got)
	}
	if len(got.Certificates) != 2 || got.Certificates[0].Label != "证书颁发机构（CA）" ||
		got.Certificates[1].Label != "客户端证书" || got.Certificates[0].CommonName != "kubernetes" {
		t.Fatalf("证书清单不对: %+v", got.Certificates)
	}
}

func TestExpirationsThresholds(t *testing.T) {
	withFixedClock(t)
	for _, tc := range []struct {
		days int
		want string
	}{{60, "warning"}, {20, "danger"}, {-5, "expired"}} {
		cred := &Credential{EncryptedKubeconfig: encrypted(t, kubeconfigWith(makeCertPEM(t, tc.days, "x"), "", ""))}
		got := Expirations(cred)
		if got.Status != tc.want {
			t.Fatalf("%d 天应为 %s，实得 %s", tc.days, tc.want, got.Status)
		}
	}
}

func TestExpirationsDegradesWithoutRaising(t *testing.T) {
	withFixedClock(t)
	token := &Credential{EncryptedKubeconfig: encrypted(t, kubeconfigWith("", "", "ey.fake"))}
	got := Expirations(token)
	if got.Status != "unknown" || len(got.Certificates) != 0 || !strings.Contains(got.Message, "Token") {
		t.Fatalf("Token 认证应给中文说明: %+v", got)
	}
	if got := Expirations(nil); got.Status != "unknown" || !strings.Contains(got.Message, "没有托管 KubeConfig 凭据") {
		t.Fatalf("无凭据时应给中文说明: %+v", got)
	}
	got = Expirations(&Credential{EncryptedKubeconfig: "not-a-valid-ciphertext"})
	if got.Status != "unknown" || len(got.Certificates) != 0 {
		t.Fatalf("坏密文不能抛异常: %+v", got)
	}
}

func TestExpirationsFallsBackToStoredCertificate(t *testing.T) {
	withFixedClock(t)
	ca := base64.StdEncoding.EncodeToString([]byte(makeCertPEM(t, 120, "fallback")))
	cred := &Credential{
		EncryptedKubeconfig: encrypted(t, "这不是 YAML: ["),
		EncryptedCA: encrypted(t, ca),
	}
	got := Expirations(cred)
	if len(got.Certificates) != 1 || got.Status != "ok" {
		t.Fatalf("应回落到单独存储的证书副本: %+v", got)
	}
	if !strings.Contains(got.Message, "KubeConfig 解析失败") || !strings.Contains(got.Message, "副本") {
		t.Fatalf("回落原因必须说出来: %q", got.Message)
	}
}

func TestCertificateSummaryCarriesEarliest(t *testing.T) {
	withFixedClock(t)
	cred := &Credential{EncryptedKubeconfig: encrypted(t, kubeconfigWith(
		makeCertPEM(t, 200, "ca"), makeCertPEM(t, 45, "admin"), ""))}
	summary := CertificateSummary(Cluster{ID: 7, Name: "prod"}, cred)
	if summary["cluster_id"] != int64(7) || summary["status"] != "warning" {
		t.Fatalf("摘要不对: %+v", summary)
	}
	next := summary["next"].(map[string]any)
	if next["label"] != "客户端证书" || next["days_left"] != int64(45) {
		t.Fatalf("最近一张证书不对: %+v", next)
	}
}
