// Command k8s-corpus 是差分语料的新实现侧 harness：stdin 读 payload，stdout 写 JSON。
// 与 corpus/reference_cmd.py 同契约；由 diff_corpus.py verify 驱动，不参与生产构建。
package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	svc "gitcode.com/opic-ontology/opic-techbase/internal/service/k8s"
)

type request struct {
	Op     string `json:"op"`
	Secret string `json:"secret"`
	Legacy string `json:"legacy"`
	Value  string `json:"value"`
	Error  string `json:"error"`
	Days   int64  `json:"days"`
}

func main() {
	raw, _ := io.ReadAll(os.Stdin)
	// 编译内核用例走 compile.go（同一份 payload，不同 op 集合）。
	var probe struct {
		Op string `json:"op"`
	}
	_ = json.Unmarshal(raw, &probe)
	if isCompileOp(probe.Op) {
		runCompile(raw)
		return
	}

	var req request
	_ = json.Unmarshal(raw, &req)
	var value any
	switch req.Op {
	case "encrypt":
		cipher, err := svc.NewSecretCipher(req.Secret, req.Legacy)
		if err != nil {
			value = ""
		} else {
			token, _ := cipher.Encrypt(req.Value)
			value = token
		}
	case "decrypt":
		cipher, err := svc.NewSecretCipher(req.Secret, req.Legacy)
		if err != nil {
			value = ""
		} else {
			value = cipher.Decrypt(req.Value)
		}
	case "normalize":
		value = svc.NormalizeKubeconfigText(req.Value)
	case "parse":
		meta, err := svc.ParseKubeconfigText(req.Value)
		if err != nil {
			value = map[string]any{"error": err.Error()}
		} else {
			value = meta
		}
	case "cert_status":
		value = svc.CertificateStatus(req.Days)
	case "translate_error":
		value = svc.TranslateK8sError(errors.New(req.Error))
	default:
		value = "unknown op: " + req.Op
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"value": value})
}
