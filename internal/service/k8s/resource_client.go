// Package k8s —— Kubernetes 通用 REST 客户端。
//
// 为什么不引 client-go：上游用 Python kubernetes SDK，但资源浏览只涉及标准 REST
// 读写（list/get/patch/delete + 子资源），底座 probe.go 已有完整的 kubeconfig 解析、
// mTLS 与错误分类。复用同一套接缝可保持离线构建（无外网拉模块），且二进制不膨胀。
// exec / 日志流需要 SPDY，另由终端模块处理（B4）。
package k8s

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	k8sRequestTimeout = 20 * time.Second
	// 大型集群的 Secret/ConfigMap 全量列表可轻松超过 8 MiB（集群 cic3fs 的
	// /api/v1/secrets 约 8.5 MiB）；此前 8 MiB 截断会让 json.Unmarshal 报
	// "unexpected end of JSON input"，配置与密钥/Helm/统计三页同时失败。
	k8sBodyLimit = 128 << 20
)

// k8sREST 是单集群的 REST 句柄：server 已去掉尾部斜杠，token 来自 kubeconfig（若有）。
type k8sREST struct {
	server string
	token  string
	client *http.Client
}

// k8sConnInfo 是从 kubeconfig 解出的连接要素，REST 与 WebSocket exec 共用同一套
// server / token / TLS 口径，避免两条路径对证书或 tls-server-name 的处理漂移。
type k8sConnInfo struct {
	server    string
	token     string
	tlsConfig *tls.Config
}

// newK8sConnInfo 校验集群与凭据状态，并从加密 kubeconfig 构造连接要素。
func newK8sConnInfo(clusterID int64) (*k8sConnInfo, error) {
	cluster, err := clusterDB.GetCluster(clusterID)
	if err != nil {
		return nil, err
	}
	if cluster == nil {
		return nil, errors.New("未找到指定的 K8s 集群")
	}
	if cluster.Status == "disabled" {
		return nil, errors.New("当前集群已禁用，不能查询资源")
	}
	cred, err := clusterDB.GetCredential(clusterID)
	if err != nil {
		return nil, err
	}
	if cred == nil || cred.EncryptedKubeconfig == "" {
		return nil, errors.New("集群未配置 kubeconfig 凭据，请先在集群接入中导入")
	}
	raw := cipherForRead().Decrypt(cred.EncryptedKubeconfig)
	meta, err := ParseKubeconfigText(raw)
	if err != nil {
		return nil, err
	}
	server := strings.TrimRight(meta.APIServer, "/")
	if server == "" {
		server = strings.TrimRight(cluster.APIServer, "/")
	}
	if server == "" {
		return nil, errors.New("kubeconfig 中没有可用的 API Server 地址")
	}
	// 经 SSH 隧道/负载均衡访问时，证书 SAN 与连接地址不同，按 kubeconfig 的 tls-server-name 校验。
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: meta.TLSServerName}
	if ca := decodeMaterial(meta.CertificateAuthorityData); len(ca) > 0 {
		pool := x509.NewCertPool()
		if pool.AppendCertsFromPEM(ca) {
			tlsConfig.RootCAs = pool
		}
	}
	if certPEM, keyPEM := decodeMaterial(meta.ClientCertificateData), decodeMaterial(meta.ClientKeyData); len(certPEM) > 0 && len(keyPEM) > 0 {
		pair, err := tls.X509KeyPair(certPEM, keyPEM)
		if err != nil {
			return nil, fmt.Errorf("kubeconfig 客户端证书无效：%w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{pair}
	}
	return &k8sConnInfo{server: server, token: meta.Token, tlsConfig: tlsConfig}, nil
}

// newK8sRESTForCluster 从库里的加密 kubeconfig 构造句柄；调用方负责集群存在性校验。
func newK8sRESTForCluster(clusterID int64) (*k8sREST, error) {
	info, err := newK8sConnInfo(clusterID)
	if err != nil {
		return nil, err
	}
	return &k8sREST{
		server: info.server,
		token:  info.token,
		client: &http.Client{Timeout: k8sRequestTimeout, Transport: &http.Transport{TLSClientConfig: info.tlsConfig}},
	}, nil
}

// resolveClusterID 对齐上游 select_preferred_cluster：显式 cluster 优先，否则取首个可用集群。
// 移植侧不做组织级过滤（底座用户均属同一组织），但保留 disabled 排除语义。
func resolveClusterID(requested string) (int64, error) {
	if strings.TrimSpace(requested) != "" {
		var id int64
		if _, err := fmt.Sscanf(strings.TrimSpace(requested), "%d", &id); err != nil || id <= 0 {
			return 0, errors.New("cluster 参数不是合法的集群 ID")
		}
		c, err := clusterDB.GetCluster(id)
		if err != nil {
			return 0, err
		}
		if c == nil {
			return 0, errors.New("未找到可访问的 K8s 集群，请先接入集群")
		}
		return id, nil
	}
	rows, _, err := clusterDB.ListClusters(ClusterQuery{Page: 1, Size: 200})
	if err != nil {
		return 0, err
	}
	for _, row := range rows {
		if row.Status != "disabled" {
			return row.ID, nil
		}
	}
	return 0, errors.New("未找到可访问的 K8s 集群，请先在集群接入中导入或启用集群")
}

// do 发送一次 REST 请求并把 JSON 响应解到 out；out 为 nil 时只读状态码。
func (r *k8sREST) do(method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, r.server+path, reader)
	if err != nil {
		return err
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, k8sBodyLimit+1))
	if err != nil {
		return err
	}
	if len(payload) > k8sBodyLimit {
		return fmt.Errorf("K8s API %s 响应超过 %d MiB 上限，请缩小查询范围", path, k8sBodyLimit>>20)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &K8sAPIError{Status: resp.StatusCode, Reason: resp.Status, Body: string(payload)}
	}
	if out == nil || len(payload) == 0 {
		return nil
	}
	return json.Unmarshal(payload, out)
}

// list 读取一个资源列表路径的 items（K8s list 响应统一是 {"items":[...]}）。
func (r *k8sREST) list(path string) ([]map[string]any, error) {
	var raw struct {
		Items []map[string]any `json:"items"`
	}
	if err := r.do(http.MethodGet, path, nil, &raw); err != nil {
		return nil, err
	}
	if raw.Items == nil {
		return []map[string]any{}, nil
	}
	return raw.Items, nil
}

// text 读纯文本响应，用于 Pod 日志。
func (r *k8sREST) text(path string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, r.server+path, nil)
	if err != nil {
		return "", err
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &K8sAPIError{Status: resp.StatusCode, Reason: resp.Status, Body: string(raw)}
	}
	return string(raw), nil
}

// nsPath 生成 namespaced / all-namespaces 路径。集群级资源忽略 namespace。
func nsPath(namespace, namespaced, all string) string {
	if strings.TrimSpace(namespace) != "" {
		return "/api/v1/namespaces/" + namespace + namespaced
	}
	return all
}

// sortedKeys 保证 map 序列化后的展示顺序稳定（标签、注解、摘要）。
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
