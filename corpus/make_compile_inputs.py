#!/usr/bin/env python3
"""生成编译内核的差分语料输入文件（一次性脚本，产物入仓；本文件保留以便复现）。

只写 `*.input.json`，`*.expected.json` 一律由 `diff_corpus.py record` 用
`corpus/reference_compile.py`（参照实现）录制，绝不手写。
"""
import json
from pathlib import Path

CORPUS = Path(__file__).resolve().parent


def base_spec(**over):
    spec = {
        "cluster_slug": "demo",
        "topology_mode": "ha",
        "node_naming": "auto",
        "api_server_port": 6443,
        "runtime": "docker",
        "cni_plugin": "calico",
        "kube_proxy_mode": "iptables",
        "service_cidr": "10.68.0.0/16",
        "pod_cidr": "172.20.0.0/16",
        "lb_mode": "none",
        "lb_vip": "",
        "metrics_server": False,
        "nginx_ingress": False,
        "cert_validity_enabled": False,
        "ca_validity_years": 0,
        "cert_validity_years": 0,
        "data_dir_enabled": False,
        "data_dir": "",
        "kubernetes_version": "1.29",
        "kubeasz_version": "3.6.7",
    }
    spec.update(over)
    return spec


def node(id_, ip, roles, **over):
    item = {"id": id_, "ip_address": ip, "roles": roles}
    item.update(over)
    return item


HA3 = [
    node(1, "10.0.0.11", ["master", "etcd"]),
    node(2, "10.0.0.12", ["master", "etcd"]),
    node(3, "10.0.0.13", ["master", "etcd"]),
]

CASES = {
    # —— 渲染 inventory ——
    "compile-hosts-ha3": {
        "note": "三控制面：段内命名、ex_lb 段保留空段头、all:vars 覆盖",
        "payload": {"op": "render_hosts", "spec": base_spec(), "nodes": HA3},
    },
    "compile-hosts-aio": {
        "note": "AIO 单节点：走 hosts.allinone 模板，etcd 由 master 兜底",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(topology_mode="aio"),
            "nodes": [node(1, "10.0.0.11", ["master", "etcd", "node"])],
        },
    },
    "compile-hosts-nat": {
        "note": "节点在 NAT 后：主机名取 cluster_ip，另写 ansible_host",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(),
            "nodes": [
                node(1, "203.0.113.11", ["master", "etcd"], cluster_ip="10.0.0.11"),
                node(2, "203.0.113.12", ["master", "etcd"], cluster_ip="10.0.0.12"),
                node(3, "203.0.113.13", ["master", "etcd"], cluster_ip="10.0.0.13"),
            ],
        },
    },
    "compile-hosts-ssh-credentials": {
        "note": "非 root 用户 + 非 22 端口：ansible_ssh_user / ansible_ssh_port 必须写进主机行",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(),
            "nodes": [
                node(1, "10.0.0.11", ["master", "etcd"], ssh_user="ops", ssh_port=2222),
            ],
            "credentials": {"10.0.0.11": {"user": "deploy", "port": 2200}},
        },
    },
    "compile-hosts-manual-names": {
        "note": "手工命名：大小写归一为小写；master 兼 node 时两段同名",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(node_naming="manual"),
            "nodes": [
                node(1, "10.0.0.11", ["master", "etcd", "node"], node_name="Master-A"),
                node(2, "10.0.0.12", ["master", "etcd"], node_name="master-b"),
                node(3, "10.0.0.13", ["node"], node_name="worker-c"),
            ],
        },
    },
    "compile-hosts-manual-name-invalid": {
        "note": "非法节点名：中文文案逐字对齐（大写会被先归一小写，故用下划线触发）",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(node_naming="manual"),
            "nodes": [node(1, "10.0.0.11", ["master"], node_name="master_01")],
        },
    },
    "compile-hosts-etcd-fallback": {
        "note": "没有 etcd 角色：etcd 段由 master 地址兜底填充",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(),
            "nodes": [
                node(1, "10.0.0.11", ["master"]),
                node(2, "10.0.0.12", ["master"]),
                node(3, "10.0.0.13", ["node"]),
            ],
        },
    },
    "compile-hosts-no-master": {
        "note": "没有 master：编译期直接拒绝",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(),
            "nodes": [node(1, "10.0.0.11", ["node"])],
        },
    },
    "compile-hosts-worker-index": {
        "note": "工作节点按 kube_node 段内序号编号（控制面占前三位）",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(),
            "nodes": HA3 + [
                node(4, "10.0.0.21", ["node"]),
                node(5, "10.0.0.22", ["node"]),
            ],
        },
    },
    # —— 外部入口三模式 ——
    "compile-lb-self-dedicated": {
        "note": "自建 l4lb：两台专用机器，一主一备，端口随 apiserver",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100", api_server_port=8443),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
        },
    },
    "compile-lb-self-shared": {
        "note": "负载均衡与集群节点同机：写 LB_LISTEN_ADDRESS 收窄监听地址",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100"),
            "nodes": [
                node(1, "10.0.0.11", ["master", "etcd", "loadbalancer"]),
                node(2, "10.0.0.12", ["master", "etcd", "loadbalancer"]),
                node(3, "10.0.0.13", ["master", "etcd"]),
            ],
        },
    },
    "compile-lb-self-single": {
        "note": "只有一台负载均衡：keepalived 无 unicast 对端，拒绝",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100"),
            "nodes": HA3 + [node(4, "10.0.0.101", ["loadbalancer"])],
        },
    },
    "compile-lb-self-no-vip": {
        "note": "自建模式未填 VIP",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
        },
    },
    "compile-lb-self-bad-vip": {
        "note": "VIP 不是合法 IPv4",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
        },
    },
    "compile-lb-self-vip-loopback": {
        "note": "VIP 是环回地址",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="127.0.0.1"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
        },
    },
    "compile-lb-self-vip-taken": {
        "note": "VIP 与某台机器地址相同",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.13"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
        },
    },
    "compile-lb-cloud-ok": {
        "note": "云内网负载均衡：不渲染 ex_lb 主机行，地址只进证书 SAN",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="cloud", lb_vip="198.51.100.10"),
            "nodes": HA3,
        },
    },
    "compile-lb-cloud-in-pod-cidr": {
        "note": "云 LB 地址落在容器网段里",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="cloud", lb_vip="172.20.5.9"),
            "nodes": HA3,
        },
    },
    "compile-lb-cloud-with-lb-machine": {
        "note": "云模式不允许再有负载均衡机器",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="cloud", lb_vip="198.51.100.10"),
            "nodes": HA3 + [node(4, "10.0.0.101", ["loadbalancer"])],
        },
    },
    "compile-lb-cloud-no-vip": {
        "note": "云模式未填地址",
        "payload": {"op": "render_hosts", "spec": base_spec(lb_mode="cloud"), "nodes": HA3},
    },
    "compile-lb-unknown-mode": {
        "note": "模型里出现意料之外的 lb_mode：一律按 none，残留 VIP 不得进配置",
        "payload": {
            "op": "render_hosts",
            "spec": base_spec(lb_mode="keepalived", lb_vip="10.0.0.100"),
            "nodes": HA3,
        },
    },
    # —— 渲染 config.yml ——
    "compile-config-basic": {
        "note": "占位符替换、K8S_VER 去 v、CLUSTER_NAME、证书块整块改写",
        "payload": {"op": "render_config", "spec": base_spec(), "nodes": HA3},
    },
    "compile-config-cert-validity": {
        "note": "证书年限折算小时：CA 10 年 = 87600h，组件 1 年 = 8760h",
        "payload": {
            "op": "render_config",
            "spec": base_spec(cert_validity_enabled=True, ca_validity_years=10, cert_validity_years=1),
            "nodes": HA3,
        },
    },
    "compile-config-data-dir": {
        "note": "数据目录三兄弟跟随 data_dir，尾部斜杠被吃掉",
        "payload": {
            "op": "render_config",
            "spec": base_spec(data_dir_enabled=True, data_dir="/data/k8s/"),
            "nodes": HA3,
        },
    },
    "compile-config-cloud-vip-in-san": {
        "note": "云 LB 地址进证书 SAN，追加在节点地址之后",
        "payload": {
            "op": "render_config",
            "spec": base_spec(lb_mode="cloud", lb_vip="198.51.100.10"),
            "nodes": HA3,
        },
    },
    "compile-config-missing-vars": {
        "note": "ezdown 缺版本变量：按映射表顺序报缺失项",
        "payload": {
            "op": "render_config",
            "spec": base_spec(),
            "nodes": HA3,
            "variables": {"K8S_BIN_VER": "v1.29.4"},
        },
    },
    "compile-config-residual": {
        "note": "模板里有映射表覆盖不到的占位符：残留检查必须报错",
        "payload": {
            "op": "render_config",
            "spec": base_spec(),
            "nodes": HA3,
        },
        "payload_extra": {"config_template_suffix": 'WEIRD: "__weird_ver__"\n'},
    },
    # —— 生成后自检 ——
    "compile-validate-ok": {
        "note": "正常产物自检通过",
        "payload": {"op": "validate", "spec": base_spec(), "nodes": HA3},
    },
    "compile-validate-role-mismatch": {
        "note": "工作节点被写进 [kube_master] 段",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3 + [node(4, "10.0.0.21", ["node"])],
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.21\n\n"
                "[kube_node]\n10.0.0.21\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\nCLUSTER_NAME: \"demo\"\n",
        },
    },
    "compile-validate-unknown-address": {
        "note": "inventory 里出现任务节点之外的地址",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3,
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n10.9.9.9\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-missing-section-entry": {
        "note": "节点有角色却没进对应段",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3 + [node(4, "10.0.0.21", ["node"])],
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-lb-section-missing": {
        "note": "机器标了负载均衡角色，但 [ex_lb] 段里没有它",
        "payload": {
            "op": "validate",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-name-conflict": {
        "note": "同一台机器在两个段里有两个节点名",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3,
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11 k8s_nodename='master-01'\n\n"
                "[kube_node]\n10.0.0.11 k8s_nodename='worker-09'\n\n[ex_lb]\n\n"
                "[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-duplicate-name": {
        "note": "同一个节点名落在两台机器上",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": [
                node(1, "10.0.0.11", ["master"]),
                node(2, "10.0.0.12", ["master"]),
            ],
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n"
                "10.0.0.11 k8s_nodename='master-01'\n10.0.0.12 k8s_nodename='master-01'\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-sensitive": {
        "note": "生成物里出现明文密码字段：必须拒绝",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3,
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\nansible_password: \"hunter2\"\n",
        },
    },
    "compile-validate-base-dir-mismatch": {
        "note": "inventory 的 base_dir 与平台安装目录不一致",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3,
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"/etc/kubeasz\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    "compile-validate-bin-dir-relative": {
        "note": "bin_dir 必须是绝对路径",
        "payload": {
            "op": "validate",
            "spec": base_spec(),
            "nodes": HA3,
            "hosts": (
                "[etcd]\n10.0.0.11\n\n[kube_master]\n10.0.0.11\n10.0.0.12\n10.0.0.13\n\n"
                "[kube_node]\n\n[ex_lb]\n\n[all:vars]\nbase_dir=\"<kubeasz_root>\"\nbin_dir=\"opt/kube/bin\"\n"
            ),
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    # —— 纯函数 ——
    "compile-node-names-cross-section": {
        "note": "node_name_map：master 兼 node 时两段同名，纯工作节点按段内序号",
        "payload": {
            "op": "node_names",
            "spec": base_spec(),
            "nodes": [
                node(1, "10.0.0.11", ["master", "node"]),
                node(2, "10.0.0.12", ["master"]),
                node(3, "10.0.0.13", ["node"]),
                node(4, "10.0.0.14", ["node"]),
                node(9, "10.0.0.19", ["loadbalancer"]),
            ],
        },
    },
    "compile-cert-hosts-dedup": {
        "note": "证书 SAN：逐台先填的地址后网卡地址，额外地址追加，去重保序",
        "payload": {
            "op": "cert_hosts",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100"),
            "nodes": [
                node(1, "203.0.113.11", ["master"], cluster_ip="10.0.0.11"),
                node(2, "10.0.0.12", ["master"]),
            ],
            "extra_hosts": ["10.0.0.100", "10.0.0.11", ""],
        },
    },
    "compile-hash": {
        "note": "归并哈希：hosts\\x00config 的 SHA-256（分隔符不可省，否则拼接歧义）",
        "payload": {
            "op": "hash",
            "hosts": "[kube_master]\n10.0.0.11\n",
            "config": "K8S_VER: \"1.29.4\"\n",
        },
    },
    # —— 整条编译 ——
    "compile-full-ha": {
        "note": "端到端编译：产物落盘、哈希、节点数、LB 摘要、版本解析",
        "payload": {
            "op": "compile",
            "spec": base_spec(lb_mode="self", lb_vip="10.0.0.100"),
            "nodes": HA3 + [
                node(4, "10.0.0.101", ["loadbalancer"]),
                node(5, "10.0.0.102", ["loadbalancer"]),
            ],
            "credentials": {"10.0.0.11": {"user": "root", "port": 22}},
        },
    },
    "compile-version-warning": {
        "note": "所选版本与制品二进制版本不一致：按制品为准并产出告警",
        "payload": {
            "op": "compile",
            "spec": base_spec(kubernetes_version="1.30"),
            "nodes": HA3,
        },
    },
    "compile-no-nodes": {
        "note": "没有任何目标节点",
        "payload": {"op": "compile", "spec": base_spec(), "nodes": []},
    },
    "compile-layout-missing": {
        "note": "kubeasz 工作区缺模板：报缺失清单（此处靠删掉模板文件模拟）",
        "payload": {"op": "compile", "spec": base_spec(), "nodes": HA3},
        "payload_extra": {"remove_files": ["example/hosts.allinone"]},
    },
}


def main():
    written = 0
    for name, case in CASES.items():
        payload = dict(case["payload"])
        payload.update(case.get("payload_extra", {}))
        document = {"payload": payload, "note": case.get("note", "")}
        path = CORPUS / f"{name}.input.json"
        path.write_text(json.dumps(document, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        written += 1
    print(f"写出 {written} 份输入")


if __name__ == "__main__":
    main()
