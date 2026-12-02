// Package k8s —— 集群连通探测接缝与错误分类。
// 参照：k8smanager k8s_cluster/services.py:337-401 + k8s_resource/services/errors.py。
package k8s

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ProbeResult 是探测结果（与参照 probe_cluster 的返回键一一对应）。
type ProbeResult struct {
	Status         string         `json:"status"`
	Message        string         `json:"message"`
	LatencyMS      int64          `json:"latency_ms"`
	KubeVersion    string         `json:"kube_version"`
	NodeCount      int64          `json:"node_count"`
	RuntimeVersion string         `json:"runtime_version"`
	NetworkPlugin  string         `json:"network_plugin"`
	NodeSummary    map[string]any `json:"node_summary"`
}

// ProbeCluster 是接缝：测试注入脚本化实现，生产走真实 Kubernetes API。
var ProbeCluster = probeClusterHTTP

// probeTimeout 与参照实现的 _request_timeout=8 对齐：丢包地址不能挂住部署收尾的登记步骤。
const probeTimeout = 8 * time.Second

// TranslateK8sError 的分支顺序逐条对齐参照 errors.py：先状态码，再 URL/连接类关键词。
func TranslateK8sError(err error) string {
	if err == nil {
		return ""
	}
	raw := err.Error()
	status := 0
	var apiErr *K8sAPIError
	if errors.As(err, &apiErr) {
		status = apiErr.Status
		errText := ""
		if apiErr.Err != nil {
			errText = apiErr.Err.Error()
		}
		raw = strings.Join([]string{
			strconv.Itoa(apiErr.Status), apiErr.Reason, apiErr.Body, errText,
		}, " ")
	}
	lowered := strings.ToLower(raw)
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(lowered, part) {
				return true
			}
		}
		return false
	}
	switch {
	case status == 401 || strings.Contains(raw, "401") || has("unauthorized"):
		return "Kubernetes 凭据已过期或无效，请重新导入集群凭据"
	case status == 403 || strings.Contains(raw, "403") || has("forbidden"):
		return "当前凭据没有访问该 Kubernetes 资源的权限"
	case status == 404 || strings.Contains(raw, "404") || has("not found"):
		return "Kubernetes 资源不存在或已被删除"
	case status == 409 || strings.Contains(raw, "409") || has("conflict", "already exists"):
		return "Kubernetes 资源版本冲突或同名资源已存在，请刷新后重试"
	case status == 422 || strings.Contains(raw, "422") || has("unprocessable entity", "invalid"):
		return "Kubernetes 资源字段校验失败，请检查 YAML 或表单参数"
	case status == 429 || strings.Contains(raw, "429") || has("too many requests", "rate limit"):
		return "Kubernetes API Server 请求过多已被限流，请稍后重试"
	case status >= 500 && status <= 599:
		return "Kubernetes API Server 内部异常，请稍后重试或检查集群控制面"
	case has("500", "502", "503", "504", "internal server error", "service unavailable"):
		return "Kubernetes API Server 内部异常，请稍后重试或检查集群控制面"
	case has("connection refused", "actively refused"):
		return "无法连接 Kubernetes API Server，请检查地址、网络和防火墙"
	case has("httpsconnection", "max retries", "connection aborted", "connection reset"):
		return "Kubernetes API Server 网络连接不稳定，请稍后刷新重试"
	case has("timed out", "timeout"):
		return "Kubernetes API Server 响应超时，请稍后重试"
	case has("certificate", "ssl"):
		return "Kubernetes API Server 证书校验失败，请检查 kubeconfig 证书配置"
	case has("no route to host", "network is unreachable"):
		return "无法访问 Kubernetes API Server 网络，请检查路由和网络连通性"
	}
	return raw
}

// K8sAPIError 让 HTTP 状态码参与错误分类，避免只看正文里的数字。
type K8sAPIError struct {
	Status int
	Reason string
	Body   string
	Err    error
}

func (e *K8sAPIError) Error() string {
	return fmt.Sprintf("%d %s %s", e.Status, e.Reason, e.Body)
}

func (e *K8sAPIError) Unwrap() error { return e.Err }

type k8sVersionResponse struct {
	GitVersion string `json:"gitVersion"`
}

type k8sNodeCondition struct {
	Type   string `json:"type"`
	Status string `json:"status"`
}

type k8sNode struct {
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Status struct {
		NodeInfo struct {
			ContainerRuntimeVersion string `json:"containerRuntimeVersion"`
			KubeletVersion          string `json:"kubeletVersion"`
		} `json:"nodeInfo"`
		Conditions []k8sNodeCondition `json:"conditions"`
	} `json:"status"`
}

type k8sNodeList struct {
	Items []k8sNode `json:"items"`
}

// SummarizeNodes 汇总每台节点的 kubelet 版本与 Ready 状态（升级预检的数据源）。
func SummarizeNodes(nodes []k8sNode) map[string]any {
	details := make([]map[string]any, 0, len(nodes))
	versions := map[string]int{}
	ready := 0
	notReady := []string{}
	for _, node := range nodes {
		isReady := false
		for _, condition := range node.Status.Conditions {
			if condition.Type == "Ready" && condition.Status == "True" {
				isReady = true
			}
		}
		if isReady {
			ready++
		} else {
			notReady = append(notReady, node.Metadata.Name)
		}
		v := node.Status.NodeInfo.KubeletVersion
		if v != "" {
			versions[v]++
		}
		details = append(details, map[string]any{
			"name": node.Metadata.Name, "kubelet_version": v, "ready": isReady,
		})
	}
	return map[string]any{
		"total": len(nodes), "ready": ready, "not_ready": notReady,
		"versions": versions, "details": details,
	}
}

func decodeMaterial(value string) []byte {
	if value == "" {
		return nil
	}
	if decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value)); err == nil && strings.Contains(string(decoded), "-----BEGIN") {
		return decoded
	}
	return []byte(value)
}

func probeClusterHTTP(cluster Cluster, cred *Credential) (ProbeResult, error) {
	if cred == nil || cred.EncryptedKubeconfig == "" {
		return ProbeResult{}, errors.New("集群未配置 kubeconfig 凭据")
	}
	raw := cipherForRead().Decrypt(cred.EncryptedKubeconfig)
	meta, err := ParseKubeconfigText(raw)
	if err != nil {
		return ProbeResult{}, err
	}
	// tls-server-name：kubeconfig 经隧道/LB 访问时，证书 SAN 与实际连接地址不同（标准字段）。
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: meta.TLSServerName}
	if ca := decodeMaterial(meta.CertificateAuthorityData); len(ca) > 0 {
		pool := x509.NewCertPool()
		if pool.AppendCertsFromPEM(ca) {
			tlsConfig.RootCAs = pool
		}
	}
	certPEM, keyPEM := decodeMaterial(meta.ClientCertificateData), decodeMaterial(meta.ClientKeyData)
	if len(certPEM) > 0 && len(keyPEM) > 0 {
		pair, err := tls.X509KeyPair(certPEM, keyPEM)
		if err != nil {
			return ProbeResult{}, err
		}
		tlsConfig.Certificates = []tls.Certificate{pair}
	}
	client := &http.Client{Timeout: probeTimeout, Transport: &http.Transport{TLSClientConfig: tlsConfig}}
	server := strings.TrimRight(meta.APIServer, "/")
	get := func(path string, target any) error {
		req, err := http.NewRequest(http.MethodGet, server+path, nil)
		if err != nil {
			return err
		}
		if meta.Token != "" {
			req.Header.Set("Authorization", "Bearer "+meta.Token)
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, k8sBodyLimit+1))
		if len(body) > k8sBodyLimit {
			return fmt.Errorf("K8s API %s 响应超过 %d MiB 上限", path, k8sBodyLimit>>20)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return &K8sAPIError{Status: resp.StatusCode, Reason: resp.Status, Body: string(body)}
		}
		return json.Unmarshal(body, target)
	}

	started := time.Now()
	var version k8sVersionResponse
	if err := get("/version", &version); err != nil {
		return ProbeResult{}, err
	}
	var nodes k8sNodeList
	if err := get("/api/v1/nodes", &nodes); err != nil {
		return ProbeResult{}, err
	}
	latency := time.Since(started).Milliseconds()
	runtimes := map[string]bool{}
	for _, node := range nodes.Items {
		if rt := node.Status.NodeInfo.ContainerRuntimeVersion; rt != "" {
			runtimes[rt] = true
		}
	}
	list := make([]string, 0, len(runtimes))
	for rt := range runtimes {
		list = append(list, rt)
	}
	sort.Strings(list)
	if len(list) > 3 {
		list = list[:3]
	}
	network := cluster.NetworkPlugin
	if network == "" {
		network = "Calico"
	}
	return ProbeResult{
		Status: "available",
		Message: fmt.Sprintf("连接成功，Kubernetes %s，节点 %d 个", version.GitVersion, len(nodes.Items)),
		LatencyMS: latency, KubeVersion: version.GitVersion, NodeCount: int64(len(nodes.Items)),
		RuntimeVersion: strings.Join(list, ", "), NetworkPlugin: network,
		NodeSummary: SummarizeNodes(nodes.Items),
	}, nil
}
