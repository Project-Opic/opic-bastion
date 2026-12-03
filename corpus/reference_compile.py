#!/usr/bin/env python3
"""部署编译内核的参照侧语料 harness（**不是产品代码**）。

从 stdin 读 payload，调用 k8smanager@1b6a1d82 的 `k8s_deployment/services/compiler.py`
真实实现，把结果写到 stdout。基线由 `diff_corpus.py record` 用本脚本录制，
新实现（Go）侧由 `var/e2e/k8s-corpus` 按同一契约复现。

两个刻意的取舍：

1. **不跑 ``django.setup()``**：编译器只依赖 ``django.conf.settings`` 里的三个部署路径
   配置，不碰 ORM。用 ``settings.configure()`` 就够，省掉整个 app 注册链与数据库。
2. **kubeasz 模板树来自 ``corpus/fixtures/kubeasz``**，每个用例拷到临时目录再用，
   这样 ``base_dir`` / ``cluster_dir`` 里出现的是临时绝对路径。两侧 harness 都把这段
   路径归一成 ``<kubeasz_root>``，语料才能在任意机器上复现。
"""
import json
import os
import shutil
import sys
from pathlib import Path
from types import SimpleNamespace

BACKEND = os.environ.get("REFERENCE_BACKEND", "/tmp/k8smgr-src/backend")
FIXTURES = Path(os.environ.get(
    "CORPUS_DIR",
    Path(__file__).resolve().parent,
)) / "fixtures" / "kubeasz"
ROOT_SENTINEL = "<kubeasz_root>"
# 固定工作区根，不随进程变化：config_hash 把 base_dir（含工作区路径）算进摘要，根目录一随机，
# 语料就永远比不中。固定到 /tmp 下的常量后，两侧 harness 的输入逐字节相同。
WORK_ROOT = Path("/tmp/kubeasz-corpus-root")


def load_compiler(state_root):
    sys.path.insert(0, BACKEND)
    from django.conf import settings

    if not settings.configured:
        settings.configure(
            K8S_DEPLOY_STATE_ROOT=str(state_root),
            K8S_DEPLOY_RUN_ROOT=str(state_root),
            K8S_DEPLOY_KUBEASZ_ROOT=str(state_root / "kubeasz"),
        )
    from k8s_deployment.services import compiler

    return compiler


def build_spec(payload):
    spec = payload.get("spec", {})
    return SimpleNamespace(
        cluster_slug=spec.get("cluster_slug", ""),
        topology_mode=spec.get("topology_mode", "ha"),
        node_naming=spec.get("node_naming", "auto"),
        api_server_port=spec.get("api_server_port", 6443),
        runtime=spec.get("runtime", "docker"),
        cni_plugin=spec.get("cni_plugin", "calico"),
        kube_proxy_mode=spec.get("kube_proxy_mode", "iptables"),
        service_cidr=spec.get("service_cidr", "10.68.0.0/16"),
        pod_cidr=spec.get("pod_cidr", "172.20.0.0/16"),
        lb_mode=spec.get("lb_mode", "none"),
        lb_vip=spec.get("lb_vip", ""),
        metrics_server=bool(spec.get("metrics_server", False)),
        nginx_ingress=bool(spec.get("nginx_ingress", False)),
        cert_validity_enabled=bool(spec.get("cert_validity_enabled", False)),
        ca_validity_years=int(spec.get("ca_validity_years", 0)),
        cert_validity_years=int(spec.get("cert_validity_years", 0)),
        data_dir_enabled=bool(spec.get("data_dir_enabled", False)),
        data_dir=spec.get("data_dir", ""),
        kubernetes_version=spec.get("kubernetes_version", ""),
        kubeasz_version=spec.get("kubeasz_version", ""),
    )


def build_nodes(payload):
    out = []
    for index, item in enumerate(payload.get("nodes", []), start=1):
        out.append(SimpleNamespace(
            id=int(item.get("id", index)),
            ip_address=item.get("ip_address", ""),
            cluster_ip=item.get("cluster_ip", "") or None,
            ssh_port=int(item.get("ssh_port", 22)),
            ssh_user=item.get("ssh_user", "root"),
            roles=list(item.get("roles", [])),
            node_name=item.get("node_name", ""),
        ))
    return out


def normalize(value, root):
    """把临时根目录归一成哨兵，保证语料跨机器可复现。"""
    if isinstance(value, str):
        return value.replace(str(root), ROOT_SENTINEL)
    if isinstance(value, list):
        return [normalize(item, root) for item in value]
    if isinstance(value, dict):
        return {key: normalize(item, root) for key, item in value.items()}
    return value


def run(payload, compiler, root):
    op = payload.get("op", "")
    suffix = payload.get("config_template_suffix") or ""
    spec = build_spec(payload)
    nodes = build_nodes(payload)
    credentials = payload.get("credentials", {})
    install_source = payload.get("install_source", "online")

    if op == "render_hosts":
        template = (root / compiler.select_hosts_template(nodes, spec.topology_mode)).read_text(encoding="utf-8")
        return compiler.render_hosts(template, spec, nodes, credentials)
    if op == "render_config":
        template = (root / compiler.CONFIG_TEMPLATE).read_text(encoding="utf-8") + suffix
        variables = payload.get("variables") or compiler.read_kubeasz_variables(root)
        return compiler.render_config(
            template, spec, variables, install_source=install_source, nodes=nodes,
        )
    if op == "node_names":
        return compiler.node_name_map(spec, nodes)
    if op == "cert_hosts":
        return compiler.certificate_hosts(nodes, extra_hosts=payload.get("extra_hosts", []))
    if op == "hash":
        return compiler.config_hash(payload.get("hosts", ""), payload.get("config", ""))
    if op == "validate":
        if payload.get("hosts") is not None:
            hosts_text = payload["hosts"].replace(ROOT_SENTINEL, str(root))
        else:
            template = (root / compiler.select_hosts_template(nodes, spec.topology_mode)).read_text(encoding="utf-8")
            hosts_text = compiler.render_hosts(template, spec, nodes, credentials)
        if payload.get("config") is not None:
            config_text = payload["config"].replace(ROOT_SENTINEL, str(root))
        else:
            template = (root / compiler.CONFIG_TEMPLATE).read_text(encoding="utf-8")
            variables = payload.get("variables") or compiler.read_kubeasz_variables(root)
            config_text = compiler.render_config(
                template, spec, variables, install_source=install_source, nodes=nodes,
            )
        compiler.validate_rendered(hosts_text, config_text, spec, nodes)
        return {"ok": True}
    if op == "compile":
        result = compiler.compile_cluster(
            spec, nodes, credentials, kubeasz_root=root, install_source=install_source,
        )
        hosts_text = Path(result["hosts_path"]).read_text(encoding="utf-8")
        config_text = Path(result["config_path"]).read_text(encoding="utf-8")
        # config_hash 与输出文本同口径：main() 的 normalize 会把工作区路径替换成
        # 哨兵，但 config_hash 是摘要串、不含路径，不会被替换命中。若仍用 compile_cluster
        # 基于真实路径算出的 hash，语料就带着机器相关摘要，换环境就比不中。
        # 这里先哨兵化再算 hash，与 Go 侧 harness 的归一化顺序一致。
        normalized_hash = compiler.config_hash(
            hosts_text.replace(str(root), ROOT_SENTINEL),
            config_text.replace(str(root), ROOT_SENTINEL),
        )
        return {
            "hosts": hosts_text,
            "config": config_text,
            "config_hash": normalized_hash,
            "template": result["template"],
            "install_source": result["install_source"],
            "resolved_versions": result["resolved_versions"],
            "node_count": result["node_count"],
            "lb": result["lb"],
            "warnings": result["warnings"],
        }
    raise SystemExit("unknown op: " + op)


def main():
    raw = sys.stdin.read().strip()
    obj = json.loads(raw) if raw else {}
    payload = obj.get("payload", obj)
    work = WORK_ROOT
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    root = work / "kubeasz"
    shutil.copytree(FIXTURES, root)
    for relative in payload.get("remove_files", []) or []:
        (root / relative).unlink(missing_ok=True)
    compiler = load_compiler(work)
    value = run(payload, compiler, root)
    print(json.dumps({"value": normalize(value, root)}, ensure_ascii=False, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:  # harness 边界把异常归一成数据；守的是文案，不是 traceback 路径
        print(json.dumps({"value": {"error": str(exc)}}, ensure_ascii=False, sort_keys=True))
