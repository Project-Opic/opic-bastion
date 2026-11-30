#!/usr/bin/env python3
"""差分语料的参照侧 harness（不是产品代码）。

从 stdin 读 {"payload": ...} 里的对象，调用 k8smanager@1b6a1d82 的真实实现，
把结果以 JSON 写到 stdout。baseline 由 `diff_corpus.py record` 用本脚本录制。
"""
import json
import os
import sys

BACKEND = os.environ.get(
    "REFERENCE_BACKEND",
    "/Users/ccoe/Documents/opic-ai/k8smanager-src/backend",
)
sys.path.insert(0, BACKEND)
os.environ.setdefault("DJANGO_SETTINGS_MODULE", "backend.settings")

import django  # noqa: E402

django.setup()

from django.conf import settings  # noqa: E402
from k8s_cluster import crypto, services  # noqa: E402
from k8s_resource.services import errors as k8s_errors  # noqa: E402


def main():
    raw = sys.stdin.read().strip()
    obj = json.loads(raw) if raw else {}
    payload = obj.get("payload", obj)
    op = payload.get("op", "")

    settings.SECRET_KEY = payload.get("secret", "corpus-secret")
    settings.LEGACY_SECRET_KEY = payload.get("legacy", "")

    if op == "encrypt":
        value = crypto.encrypt_secret(payload.get("value", ""))
    elif op == "decrypt":
        value = crypto.decrypt_secret(payload.get("value", ""))
    elif op == "normalize":
        value = services.normalize_kubeconfig_text(payload.get("value", ""))
    elif op == "parse":
        value = services.parse_kubeconfig_text(payload.get("value", ""))
    elif op == "cert_status":
        value = services.certificate_status(int(payload.get("days", 0)))
    elif op == "translate_error":
        value = k8s_errors.translate_k8s_error(Exception(payload.get("error", "")))
    else:
        raise SystemExit("unknown op: " + op)

    print(json.dumps({"value": value}, ensure_ascii=False, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:  # harness 边界把异常归一成数据；守的是文案，不是 traceback 路径
        print(json.dumps({"value": {"error": str(exc)}}, ensure_ascii=False, sort_keys=True))
