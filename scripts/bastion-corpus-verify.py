#!/usr/bin/env python3
"""参照侧 / 实现侧差分语料比对（形状级，不比可变数据）。

输入：
  corpus-bastion/reference-v3.10.3/*.json + *.status  （官方 v3.10.3 实例录制）
  corpus-bastion/impl-v3.10.3/*.json      + *.status  （opic-bastion 生产录制）
输出：
  porting-bastion/corpus-parity.json

判据（与 C008 一致）：状态码、顶层类型、对象键集合、数组元素键集合。
值差异（空库 vs 已初始化实例、IP、时间戳、文案）归为 data_only，不算缺陷。
"""
from pathlib import Path
import json

ROOT = Path(__file__).resolve().parents[1]
REF = ROOT / "corpus-bastion" / "reference-v3.10.3"
IMPL = ROOT / "corpus-bastion" / "impl-v3.10.3"
OUT = ROOT / "porting-bastion" / "corpus-parity.json"


def load(d, name):
    f = d / (name + ".json")
    s = d / (name + ".status")
    if not f.exists():
        return None, None
    raw = f.read_text(encoding="utf-8")
    try:
        body = json.loads(raw)
    except json.JSONDecodeError:
        body = raw
    status = int(s.read_text().strip()) if s.exists() else None
    return status, body


def kind(x):
    if isinstance(x, dict):
        return "object"
    if isinstance(x, list):
        return "array"
    if x is None:
        return "null"
    return type(x).__name__


def shape_keys(x):
    if isinstance(x, dict):
        return set(x)
    if isinstance(x, list) and x and isinstance(x[0], dict):
        return set(x[0])
    return set()


def main():
    # 只比对两侧都录到语料的端点；单侧缺失属于语料覆盖问题，不计入形状差分。
    names = sorted(f.stem for f in REF.glob("*.json") if (IMPL / f.name).exists())
    rows = []
    for n in names:
        rs, rb = load(REF, n)
        is_, ib = load(IMPL, n)
        rk, ik = kind(rb), kind(ib)
        rkeys, ikeys = shape_keys(rb), shape_keys(ib)
        missing = sorted(rkeys - ikeys)
        extra = sorted(ikeys - rkeys)

        issues = []
        if rs != is_:
            issues.append(f"status {rs} -> {is_}")
        if rk != ik and not (rk == "null" and ik == "array"):
            issues.append(f"top-level {rk} -> {ik}")
        if rk == ik == "object" and missing:
            issues.append("missing keys: " + ",".join(missing))
        # 实现侧空数组时无法判定元素形状（空库 vs 已初始化实例），归 data_only 而非缺陷。
        empty_impl_array = isinstance(ib, list) and len(ib) == 0
        if rk == ik == "array" and rkeys and missing and not empty_impl_array:
            issues.append("missing element keys: " + ",".join(missing))

        if issues:
            verdict = "shape_mismatch"
        elif extra:
            verdict = "implementation_superset"
        elif rb != ib:
            verdict = "data_only"
        else:
            verdict = "match"
        rows.append({
            "endpoint": n,
            "reference_status": rs,
            "impl_status": is_,
            "reference_kind": rk,
            "impl_kind": ik,
            "reference_keys": sorted(rkeys),
            "impl_keys": sorted(ikeys),
            "missing_keys": missing,
            "extra_keys": extra,
            "verdict": verdict,
            "issues": issues,
        })

    summary = {}
    for r in rows:
        summary[r["verdict"]] = summary.get(r["verdict"], 0) + 1
    payload = {
        "source": {
            "reference": "next-terminal v3.10.3 @ 192.168.3.200:18088 (官方镜像，同版本可运行后端)",
            "implementation": "opic-bastion /api/bastion @ techbase.opic-ai.ccoe.tech",
            "judgement": "形状级差分；值/长度差异归 data_only，不算缺陷",
        },
        "summary": {"total": len(rows), **summary},
        "endpoints": rows,
    }
    OUT.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"total={len(rows)} " + " ".join(f"{k}={v}" for k, v in sorted(summary.items())))
    for r in rows:
        if r["verdict"] in ("shape_mismatch", "implementation_superset"):
            print(f"  [{r['verdict']:<24}] {r['endpoint']:<26} {'; '.join(r['issues']) or ('extra: ' + ','.join(r['extra_keys'][:8]))}")
    print(f"written: {OUT}")


if __name__ == "__main__":
    main()
