// Package k8s —— kubeconfig 文本处理，行为对齐 k8smanager k8s_cluster/services.py:14-96。
package k8s

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"
)

var wrappableKeys = map[string]bool{
	"certificate-authority-data": true,
	"client-certificate-data":    true,
	"client-key-data":            true,
	"token":                      true,
}

const base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

// NormalizeKubeconfigText 把被硬折行的 base64 scalar 拼回一行；其余行只做 rstrip。
func NormalizeKubeconfigText(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	normalized := make([]string, 0, len(lines))
	pending := -1
	for _, line := range lines {
		stripped := strings.TrimSpace(line)
		if pending >= 0 && stripped != "" &&
			!strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, "-") &&
			!strings.Contains(stripped, ":") && onlyBase64(stripped) {
			normalized[pending] = strings.TrimRight(normalized[pending], " \t\r\n") + stripped
			continue
		}
		normalized = append(normalized, strings.TrimRight(line, " \t\r\n"))
		pending = -1
		if i := strings.Index(stripped, ":"); i >= 0 {
			key := strings.TrimSpace(strings.TrimLeft(stripped[:i], "- "))
			value := strings.TrimSpace(stripped[i+1:])
			if wrappableKeys[key] && value != "" {
				pending = len(normalized) - 1
			}
		}
	}
	joined := strings.TrimSpace(strings.Join(normalized, "\n"))
	if joined == "" {
		return ""
	}
	return joined + "\n"
}

func onlyBase64(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune(base64Chars, r) {
			return false
		}
	}
	return true
}

// KubeconfigMetadata 是 kubeconfig 中可安全外露的元数据与证书材料（不落明文表）。
type KubeconfigMetadata struct {
	ClusterName              string `json:"cluster_name"`
	ContextName              string `json:"context_name"`
	UserName                 string `json:"user_name"`
	APIServer                string `json:"api_server"`
	TLSServerName            string `json:"tls_server_name,omitempty"`
	CertificateAuthorityData string `json:"certificate_authority_data"`
	ClientCertificateData    string `json:"client_certificate_data"`
	ClientKeyData            string `json:"client_key_data"`
	Token                    string `json:"token"`
}

type kcNamedCluster struct {
	Name    string `yaml:"name"`
	Cluster struct {
		Server                   string `yaml:"server"`
		TLSServerName            string `yaml:"tls-server-name"`
		CertificateAuthorityData string `yaml:"certificate-authority-data"`
	} `yaml:"cluster"`
}

type kcNamedContext struct {
	Name    string `yaml:"name"`
	Context struct {
		Cluster string `yaml:"cluster"`
		User    string `yaml:"user"`
	} `yaml:"context"`
}

type kcNamedUser struct {
	Name string `yaml:"name"`
	User struct {
		ClientCertificateData string `yaml:"client-certificate-data"`
		ClientKeyData         string `yaml:"client-key-data"`
		Token                 string `yaml:"token"`
	} `yaml:"user"`
}

type kubeconfigDoc struct {
	CurrentContext string           `yaml:"current-context"`
	Clusters       []kcNamedCluster `yaml:"clusters"`
	Contexts       []kcNamedContext `yaml:"contexts"`
	Users          []kcNamedUser    `yaml:"users"`
}

// ParseKubeconfigText 解析 kubeconfig，错误文案与参照实现逐字一致。
func ParseKubeconfigText(raw string) (KubeconfigMetadata, error) {
	var doc kubeconfigDoc
	if err := yaml.Unmarshal([]byte(NormalizeKubeconfigText(raw)), &doc); err != nil {
		return KubeconfigMetadata{}, errors.New("KubeConfig 格式不是合法 YAML，请确认粘贴完整 kubeconfig，并保持原始缩进")
	}
	selectedContext := kcNamedContext{}
	if len(doc.Contexts) > 0 {
		selectedContext = doc.Contexts[0]
		for _, item := range doc.Contexts {
			if item.Name == doc.CurrentContext {
				selectedContext = item
				break
			}
		}
	}
	clusterName := selectedContext.Context.Cluster
	if clusterName == "" && len(doc.Clusters) > 0 {
		clusterName = doc.Clusters[0].Name
	}
	userName := selectedContext.Context.User
	if userName == "" && len(doc.Users) > 0 {
		userName = doc.Users[0].Name
	}
	clusterItem := kcNamedCluster{}
	if len(doc.Clusters) > 0 {
		clusterItem = doc.Clusters[0]
		for _, item := range doc.Clusters {
			if item.Name == clusterName {
				clusterItem = item
				break
			}
		}
	}
	userItem := kcNamedUser{}
	if len(doc.Users) > 0 {
		userItem = doc.Users[0]
		for _, item := range doc.Users {
			if item.Name == userName {
				userItem = item
				break
			}
		}
	}
	server := clusterItem.Cluster.Server
	if server == "" {
		return KubeconfigMetadata{}, errors.New("kubeconfig 中缺少 clusters[].cluster.server")
	}
	name := clusterName
	if name == "" {
		name = clusterItem.Name
	}
	if name == "" {
		name = "kubernetes"
	}
	contextName := doc.CurrentContext
	if contextName == "" {
		contextName = selectedContext.Name
	}
	return KubeconfigMetadata{
		ClusterName: name, ContextName: contextName, UserName: userName, APIServer: server,
		TLSServerName:            clusterItem.Cluster.TLSServerName,
		CertificateAuthorityData: clusterItem.Cluster.CertificateAuthorityData,
		ClientCertificateData:    userItem.User.ClientCertificateData,
		ClientKeyData:            userItem.User.ClientKeyData, Token: userItem.User.Token,
	}, nil
}

// KubeconfigFingerprint 是原文 SHA256，用于重复导入识别。
func KubeconfigFingerprint(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
