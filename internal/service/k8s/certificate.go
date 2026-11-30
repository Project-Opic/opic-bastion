// Package k8s —— 证书到期计算，行为对齐 k8smanager k8s_cluster/services.py:142-334。
// 全程本地解析托管凭据，零网络：集群连不上、已停用也不影响展示。
package k8s

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	CertificateDangerDays  = 30
	CertificateWarningDays = 90
)

var now = time.Now

// 凭据加解密接缝：测试注入固定密钥，生产读配置/env。
var cipherForRead = func() *SecretCipher {
	c, _ := CipherFromEnv()
	return c
}

// CertificateInfo 是单张证书的展示形状（字段名对齐参照实现的 JSON）。
type CertificateInfo struct {
	Label       string `json:"label"`
	CommonName  string `json:"common_name"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
	DaysLeft    int64  `json:"days_left"`
	Status      string `json:"status"`
}

// CertificateResult 是证书到期接口的数据形状。
type CertificateResult struct {
	Status       string            `json:"status"`
	Message      string            `json:"message"`
	DaysLeft     *int64            `json:"days_left"`
	Certificates []CertificateInfo `json:"certificates"`
}

// CertificateStatus 把剩余天数翻译成四档状态码；负数 = expired。
func CertificateStatus(daysLeft int64) string {
	if daysLeft < 0 {
		return "expired"
	}
	if daysLeft <= CertificateDangerDays {
		return "danger"
	}
	if daysLeft <= CertificateWarningDays {
		return "warning"
	}
	return "ok"
}

// DecodePEM 将 kubeconfig 里的 base64(PEM) 或裸 PEM 还原成 PEM 文本。
func DecodePEM(value string) string {
	text := strings.TrimSpace(value)
	if text == "" {
		return ""
	}
	if strings.HasPrefix(text, "-----BEGIN") {
		return text
	}
	decoded, err := base64.StdEncoding.DecodeString(text)
	if err != nil || !strings.Contains(string(decoded), "-----BEGIN") {
		return ""
	}
	return string(decoded)
}

func decryptCredentialField(cred *Credential, field string) string {
	if cred == nil {
		return ""
	}
	var value string
	switch field {
	case "encrypted_certificate_authority":
		value = cred.EncryptedCA
	case "encrypted_client_certificate":
		value = cred.EncryptedClientCertificate
	case "encrypted_client_key":
		value = cred.EncryptedClientKey
	case "encrypted_token":
		value = cred.EncryptedToken
	default:
		value = cred.EncryptedKubeconfig
	}
	if value == "" {
		return ""
	}
	return cipherForRead().Decrypt(value)
}

func certificateInfo(label, pemText string) (CertificateInfo, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		return CertificateInfo{}, fmt.Errorf("PEM 无法解析")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return CertificateInfo{}, err
	}
	name := cert.Subject.CommonName
	if name == "" {
		name = cert.Subject.String()
	}
	// 保守少报：math.Floor 与 Python 的 // 对负数一致，不会把快过期的说成还早（E005）。
	days := int64(math.Floor(cert.NotAfter.Sub(now().UTC()).Seconds() / 86400))
	return CertificateInfo{
		Label: label, CommonName: name,
		NotBefore: cert.NotBefore.UTC().Format("2006-01-02 15:04:05"),
		NotAfter:  cert.NotAfter.UTC().Format("2006-01-02 15:04:05"),
		DaysLeft: days, Status: CertificateStatus(days),
	}, nil
}

// Expirations 读取集群托管凭据里 CA / 客户端证书的有效期；任何异常降级为 unknown。
func Expirations(cred *Credential) CertificateResult {
	result := CertificateResult{Status: "unknown", Certificates: []CertificateInfo{}}
	if cred == nil || !(cred.EncryptedKubeconfig != "" || cred.EncryptedCA != "" || cred.EncryptedClientCertificate != "") {
		result.Message = "该集群没有托管 KubeConfig 凭据，平台读不到它的证书。"
		return result
	}

	metadata := KubeconfigMetadata{}
	parseError := ""
	if cred.EncryptedKubeconfig != "" {
		raw := cipherForRead().Decrypt(cred.EncryptedKubeconfig)
		parsed, err := ParseKubeconfigText(raw)
		if err != nil {
			parseError = err.Error()
		} else {
			metadata = parsed
		}
	}
	notes := []string{}
	if parseError != "" {
		notes = append(notes, fmt.Sprintf("KubeConfig 解析失败（%s），下列证书取自凭据里单独存储的副本", parseError))
	}

	certificates := make([]CertificateInfo, 0, 2)
	for _, item := range []struct{ field, label, credField string }{
		{"certificate_authority_data", "证书颁发机构（CA）", "encrypted_certificate_authority"},
		{"client_certificate_data", "客户端证书", "encrypted_client_certificate"},
	} {
		value := ""
		switch item.field {
		case "certificate_authority_data":
			value = metadata.CertificateAuthorityData
		case "client_certificate_data":
			value = metadata.ClientCertificateData
		}
		if value == "" {
			value = decryptCredentialField(cred, item.credField)
		}
		pemText := DecodePEM(value)
		if pemText == "" {
			notes = append(notes, item.label+"缺失")
			continue
		}
		info, err := certificateInfo(item.label, pemText)
		if err != nil {
			notes = append(notes, item.label+"无法解析")
			continue
		}
		certificates = append(certificates, info)
	}

	if len(certificates) == 0 {
		reason := strings.Join(notes, "；")
		if reason == "" {
			reason = "KubeConfig 里没有客户端证书"
		}
		result.Message = fmt.Sprintf("读不到可用的证书（%s）。使用 Token 认证或只导入了访问凭据的集群会出现这种情况。", reason)
		return result
	}

	days := certificates[0].DaysLeft
	for _, info := range certificates[1:] {
		if info.DaysLeft < days {
			days = info.DaysLeft
		}
	}
	result.DaysLeft = &days
	result.Status = CertificateStatus(days)
	result.Certificates = certificates
	if len(notes) > 0 {
		result.Message = fmt.Sprintf("注意：%s。", strings.Join(notes, "；"))
	}
	return result
}

// CertificateSummary 是列表页「证书到期」列的紧凑摘要。
func CertificateSummary(cluster Cluster, cred *Credential) map[string]any {
	detail := Expirations(cred)
	var next any
	if len(detail.Certificates) > 0 {
		best := detail.Certificates[0]
		for _, info := range detail.Certificates[1:] {
			if info.DaysLeft < best.DaysLeft {
				best = info
			}
		}
		next = map[string]any{
			"label": best.Label, "common_name": best.CommonName,
			"not_after": best.NotAfter, "days_left": best.DaysLeft,
		}
	}
	return map[string]any{
		"cluster_id": cluster.ID, "cluster_name": cluster.Name,
		"status": detail.Status, "message": detail.Message,
		"days_left": detail.DaysLeft, "next": next,
		"certificates": detail.Certificates,
	}
}
