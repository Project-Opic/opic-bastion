package k8s

import (
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

func nowText() string { return now().UTC().Format("2006-01-02 15:04:05") }

// nullText 把空串写成 SQL NULL，避免 TEXT 列里出现空串与 NULL 两种「没有值」（E005）。
func nullText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func notFound(msg string) error { return errcode.Fail(errcode.ErrK8sNotFound, "%s", msg) }

func stateError(msg string) error { return errcode.Fail(errcode.ErrK8sState, "%s", msg) }

func paramError(msg string) error { return errcode.Fail(errcode.ErrK8sParam, "%s", msg) }
