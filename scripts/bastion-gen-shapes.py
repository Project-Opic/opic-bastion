#!/usr/bin/env python3
"""从 next-terminal v3.10.3 前端 TypeScript 契约生成 Go 侧响应形状表。

背景：2026-12-06 线上 /bastion 报错，根因是后端对 GET 端点的默认返回形状
靠关键词启发式猜测，与前端 `as Foo[]` / `as Foo` 标注不一致。
例如 /admin/dashboard/asset-types 返回对象，前端 DashboardPage.tsx 里
`assetTypesQuery.data.map(...)` 直接抛 TypeError，根路由白屏。

本脚本把「前端声明的返回类型」变成唯一权威，生成：
  - internal/api/bastion/shapes_gen.go   （Go 常量表，stub 查表返回）
  - porting-bastion/response-shapes.json （可审计证据与覆盖率）

形状枚举：array / object / paged / scalar / null
"""
from __future__ import annotations

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SRC = ROOT / "frontend/bastion/src/api"
GOOUT = ROOT / "internal/api/bastion/shapes_gen.go"
LEDGER = ROOT / "porting-bastion/response-shapes.json"
REFERENCE = "a43c7d83519bd9af3a80e3769f96e178aff9d29c"

VERBS = ("get", "post", "put", "patch", "delete", "postForm")

# 人工核对覆盖：仅用于「前端未写 as 标注」或「契约表漏采」的端点，
# 每条必须给出可回查的前端证据，不允许凭空猜形状。
OVERRIDES: dict[str, dict[str, str]] = {
    "GET /admin/dashboard/v2/date-counter": {
        "shape": "array",
        "evidence": "src/pages/dashboard/DashboardPage.tsx:186 <AreaChart data={dateCounterQuery.data}>；recharts 要求数组，dashboard-api.ts 的 getDateCounterV2 未写 as 标注",
    },
    "GET /admin/dashboard/asset-types": {
        "shape": "array",
        "evidence": "src/api/dashboard-api.ts:33 as TypeValue[]；DashboardPage.tsx:89 assetTypesQuery.data.map(...)",
    },
    "GET /admin/dashboard/time-counter": {
        "shape": "object",
        "evidence": "src/api/dashboard-api.ts:24 as TimeCounter（字段用可选链读取，须为对象）",
    },
    "GET /admin/license": {
        "shape": "object",
        "evidence": "src/api/license-api.ts:39 getLicense() = requests.get(group) as License（对象，非 Api<T> getAll）；官方 v3.10.3 实例实测返回 9 字段对象。2026-12-06 差分语料纠正 C007 的 array 误判",
    },
    # /overview/* 四个端点在 v3 前端源码中无任何调用点（2026-12-06 grep 全仓确认为空），
    # 因此不登记形状覆盖：没有前端证据就不猜，交由既有特化 handler 处理。
}

# 会被 Dispatch 在特化端点之后、通用 CRUD 之前强制按形状处理的端点。
# 只登记人工核对过的项，避免把 Api<T> 基类的列表/详情端点从持久化层抢走。
# 2026-12-06：/admin/license 已由 specialHandlers.handleAdminLicense 按参照语料精确接管，
# 不再需要强制形状；保留空集合以免把任何 Api<T> 列表端点从真实持久化层抢走。
FORCED = set()


def gin_shape(path: str) -> str:
    """与 bastion-gen-contract.py 的 gin_shape 完全一致（参数段编号 :pN）。"""
    path = path.split("?")[0]
    parts = [p for p in path.split("/") if p != ""]
    out = []
    for i, seg in enumerate(parts):
        if "${" in seg or seg.startswith(":"):
            out.append(f":p{i}")
        else:
            out.append(seg)
    return "/" + "/".join(out)


def infer_shape(type_expr: str) -> str | None:
    t = (type_expr or "").strip()
    if not t:
        return None
    t = re.sub(r"\s+", "", t)
    if t in {"any", "unknown", "void", "Promise", "never", "object", "Object"}:
        return None
    # Promise<Foo> 剥壳
    m = re.fullmatch(r"Promise<(.+)>", t)
    if m:
        t = m.group(1)
    # 联合类型含 null/undefined：允许空值，默认取 null（如 `as UserClientCertInfo | null`）
    if re.search(r"\|\s*(null|undefined)\b", t) or re.search(r"\b(null|undefined)\s*\|", t):
        return "null"
    if t.endswith("[]") or t.startswith("Array<") or re.search(r"\b(?:Readonly)?Array<", t):
        return "array"
    if any(k in t for k in ("PageData", "Paging", "PagedResult", "PageResult", "Page<")):
        return "paged"
    if t in {"string", "number", "boolean", "Blob", "ArrayBuffer", "null", "undefined",
             "String", "Number", "Boolean"}:
        return "scalar"
    if t.startswith("Record<") or t.startswith("Map<") or t.startswith("{"):
        return "object"
    return "object"


CALL = re.compile(
    r"requests\.(get|post|put|patch|delete|postForm)"
    r"(?:<([^>]*)>)?\s*\(\s*[`'\"]([^`'\"]{1,220})[`'\"]"
)
GROUP_SUPER = re.compile(r"super\(\s*['\"`]/?([^'\"`]+)['\"`]")
GROUP_FIELD = re.compile(r"\bgroup\s*=\s*['\"`]/?([^'\"`]+)['\"`]")
AS_AFTER_CALL = re.compile(r"\s*as\s+([^;,\n]+)")
AS_TYPE_UNION = re.compile(r"[A-Za-z0-9_<>\[\]{}.,|&\s]+")


def type_after_call(text: str, end: int, generic: str) -> str:
    """只取紧随本调用右括号之后的 `as T`，不跨语句。

    早期版本直接在调用后 220 字符里 search(`) as T`)，会把**下一条语句**的
    as 标注张冠李戴（例如 DELETE /client-cert 被标成 PasswordPolicy）。
    这里做括号配对，定位本调用的收尾括号后再匹配 as。
    """
    tail = text[end:end + 500]
    depth = 1  # 调用左括号已在正则中消费
    for i, ch in enumerate(tail):
        if ch == "(":
            depth += 1
        elif ch == ")":
            depth -= 1
            if depth == 0:
                m = AS_AFTER_CALL.match(tail[i + 1:])
                if m and AS_TYPE_UNION.fullmatch(m.group(1).strip()):
                    return m.group(1).strip()
                break
    return generic or ""


def collect() -> tuple[dict[str, str], dict[str, str], list[dict], set[str]]:
    template: dict[str, str] = {}
    exact: dict[str, str] = {}
    evidence: list[dict] = []
    all_groups: set[str] = set()
    for f in sorted(SRC.glob("*.ts")):
        text = f.read_text(encoding="utf-8")
        groups: list[tuple[int, str]] = []
        for m in GROUP_SUPER.finditer(text):
            groups.append((m.start(), m.group(1).strip("/")))
        for m in GROUP_FIELD.finditer(text):
            groups.append((m.start(), m.group(1).strip("/")))
        groups.sort()
        all_groups.update(g for _, g in groups)

        for m in CALL.finditer(text):
            verb, generic, raw_path = m.group(1), m.group(2), m.group(3)
            method = "POST" if verb == "postForm" else verb.upper()
            # 取该调用之前最近的 group 定义
            group = ""
            for pos, g in groups:
                if pos < m.start():
                    group = g
                else:
                    break
            path = raw_path.replace("${this.group}", group)
            # 其余模板变量保留为占位（gin_shape 会识别 ${...} 或 :p）
            type_expr = type_after_call(text, m.end(), generic or "")
            shape = infer_shape(type_expr)
            if not shape:
                continue
            shaped = gin_shape(path)
            key = f"{method} {shaped}"
            # 后者不覆盖已有：同一形状可能被多个 API 客户端声明，取首个（按文件名字典序）
            template.setdefault(key, shape)
            if "${" not in path and "/:" not in path:
                concrete = "/" + "/".join(p for p in path.split("?")[0].split("/") if p)
                exact.setdefault(f"{method} {concrete}", shape)
            evidence.append({"source": f.name, "method": method, "path": raw_path,
                             "group": group, "type": type_expr, "shape": shape,
                             "shape_key": key})
    # 人工覆盖优先级最高
    for key, meta in OVERRIDES.items():
        sh = meta["shape"]
        method, path = key.split(" ", 1)
        template[key] = sh
        exact[key] = sh
        evidence.append({"source": "OVERRIDES", "method": method, "path": path,
                         "group": "", "type": "(人工核对)", "shape": sh,
                         "shape_key": f"{method} {gin_shape(path)}",
                         "evidence": meta["evidence"]})
    return template, exact, evidence, all_groups


def go_string(s: str) -> str:
    return json.dumps(s, ensure_ascii=False)


def main() -> int:
    template, exact, evidence, groups = collect()
    forced = {k: exact[k] for k in sorted(FORCED) if k in exact}
    # declaredShapes：前端声明过的静态 GET 端点。契约生成器把 ${this.group} 当作单段变量，
    # 而真实 group 常含斜杠（如 /admin/assets/tags 是 3 段），导致这些路径在线上匹配不到
    # 契约形状而返回 40400。此表让 Dispatch 在通用分发之前按前端声明的形状精确接管。
    # 排除项：单段 group 的列表端点（交给 handleResource 保持真实持久化）、/paging、/logo。
    single_group_paths = {"/" + g for g in groups if "/" not in g}
    declared = {}
    for key, sh in sorted(exact.items()):
        method, path = key.split(" ", 1)
        if method != "GET" or path == "/logo" or path in single_group_paths or path.endswith("/paging"):
            continue
        declared[key] = sh
    lines = [
        "// Code generated by scripts/bastion-gen-shapes.py. DO NOT EDIT.",
        f"// 参照物: next-terminal v3.10.3 @ {REFERENCE}",
        "// 形状来源：frontend/bastion/src/api/*.ts 的 TypeScript 返回类型标注",
        "// 可审计明细：porting-bastion/response-shapes.json",
        "package bastion",
        "",
        "// responseShapes 按 EndpointSpec 的路径形状（含 :pN）记录前端声明的返回形状。",
        "var responseShapes = map[string]string{",
    ]
    for k in sorted(template):
        lines.append(f"\t{go_string(k)}: {go_string(template[k])},")
    lines += ["}", "",
              "// exactResponseShapes 按不含模板变量的实际路径记录形状。",
              "var exactResponseShapes = map[string]string{"]
    for k in sorted(exact):
        lines.append(f"\t{go_string(k)}: {go_string(exact[k])},")
    lines += ["}", "",
              "// forcedShapes 需在通用资源 CRUD 之前生效的端点（人工核对，见生成脚本 FORCED）。",
              "var forcedShapes = map[string]string{"]
    for k in sorted(forced):
        lines.append(f"\t{go_string(k)}: {go_string(forced[k])},")
    lines += ["}", "",
              "// declaredShapes 是前端明确声明返回形状的静态 GET 端点。",
              "// 用于补齐契约表把 ${this.group} 当单段变量所漏掉的多段真实路径。",
              "var declaredShapes = map[string]string{"]
    for k in sorted(declared):
        lines.append(f"\t{go_string(k)}: {go_string(declared[k])},")
    lines += ["}", ""]
    GOOUT.write_text("\n".join(lines), encoding="utf-8")

    LEDGER.parent.mkdir(parents=True, exist_ok=True)
    LEDGER.write_text(json.dumps({
        "reference": REFERENCE,
        "generated_by": "scripts/bastion-gen-shapes.py",
        "rule": "前端 TypeScript 返回类型标注为唯一权威；人工覆盖须附前端证据",
        "shape_enum": ["array", "object", "paged", "scalar", "null"],
        "template_count": len(template),
        "exact_count": len(exact),
        "forced_count": len(forced),
        "declared_count": len(declared),
        "resource_groups": sorted(groups),
        "overrides": OVERRIDES,
        "shapes": template,
        "exact_shapes": exact,
        "evidence": evidence,
    }, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"模板形状 {len(template)} 条 / 精确形状 {len(exact)} 条 / 强制 {len(forced)} 条 / 声明接管 {len(declared)} 条")
    for k in sorted(FORCED):
        print(f"  forced {k} -> {forced.get(k, '(缺失!)')}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
