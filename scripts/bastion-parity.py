#!/usr/bin/env python3
"""堡垒机移植「对标自测试」：把移植后的 /api/bastion 通道与参照契约逐条比对。

判据来自参照物 next-terminal v3.10.3 前端源码（锁定 a43c7d8）：
  - 端点清单：porting-bastion/endpoint-inventory.json（由 bastion-gen-contract.py 生成）
  - 成功响应：裸数据；204 无响应体；分页 {items,total}
  - 失败响应：HTTP 非 2xx + {"message": str, "code": int}
  - 错误码文案：locales/zh-CN.json errors 段

用法：
  python3 scripts/bastion-parity.py --base https://techbase.opic-ai.ccoe.tech \
      --output porting-bastion/parity-report.json
  # 本地形态（先起 go run ./cmd/techbase）：
  python3 scripts/bastion-parity.py --base http://127.0.0.1:9680
"""
from __future__ import annotations

import argparse
import json
import re
import ssl
import sys
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
INVENTORY = ROOT / "porting-bastion" / "endpoint-inventory.json"
GROUPS = ROOT / "porting-bastion" / "api-resource-groups.json"
SHAPES = ROOT / "porting-bastion" / "response-shapes.json"
PARAM = re.compile(r"\$\{[^}]+\}|\${[^}]+}")
PARAM2 = re.compile(r":p[0-9]+")


def concrete(path: str) -> str:
    """模板端点 → 可请求的具体路径（去掉查询串、替换变量段）。"""
    path = path.split("?")[0]
    path = PARAM.sub("probe", path)
    path = PARAM2.sub("probe", path)
    if not path.startswith("/"):
        path = "/" + path
    # ${this.group} 展开后可能残留字面量，统一替换
    path = path.replace("${this.group}", "probe")
    return path


def request(base: str, method: str, path: str, cookie: str, ctx: ssl.SSLContext,
            payload=None):
    url = base.rstrip("/") + "/api/bastion" + path
    data = json.dumps(payload if payload is not None else {}).encode() \
        if method in ("POST", "PUT", "PATCH") else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    if cookie:
        req.add_header("Cookie", cookie)
    try:
        with urllib.request.urlopen(req, timeout=15, context=ctx) as resp:
            raw = resp.read().decode("utf-8", "replace")
            return resp.status, resp.headers, raw
    except urllib.error.HTTPError as e:
        return e.code, e.headers, e.read().decode("utf-8", "replace")
    except Exception as e:  # 网络/证书异常也要进报告，不能静默跳过
        return -1, {}, str(e)


def shape_of(raw: str, status: int):
    if status == 204 or raw == "":
        return "void"
    try:
        v = json.loads(raw)
    except Exception:
        return "text"
    if isinstance(v, list):
        return "array"
    if isinstance(v, dict):
        if "items" in v and "total" in v:
            return "page"
        return "object"
    if v is None:
        return "null"
    return "scalar"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default="https://techbase.opic-ai.ccoe.tech")
    ap.add_argument("--output", default="porting-bastion/parity-report.json")
    ap.add_argument("--reference", default="http://192.168.3.200:8088",
                    help="辅助对照实例（v1.3.9，仅记录版本，不作为行为判据）")
    args = ap.parse_args()

    ctx = ssl.create_default_context()
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE

    inv = json.loads(INVENTORY.read_text(encoding="utf-8"))
    results = {"base": args.base, "reference": inv["reference"],
               "endpoint_total": inv["total"], "checks": [], "summary": {}}

    # ① 登录契约（含 Cookie 与错误包络）
    status, headers, raw = request(args.base, "POST", "/login", "", ctx,
                                   {"username": "admin", "password": "admin"})
    cookie = ""
    set_cookie = headers.get("Set-Cookie", "")
    if "opic_bastion_session=" in set_cookie:
        cookie = set_cookie.split(";")[0]
    login_obj = {}
    try:
        login_obj = json.loads(raw)
    except Exception:
        pass
    results["checks"].append({"name": "login-contract", "status": status,
                              "pass": status == 200 and login_obj.get("needTotp") is False and bool(cookie),
                              "detail": {"body": raw[:200], "cookie": bool(cookie)}})
    req = urllib.request.Request(args.base.rstrip("/") + "/api/bastion/login",
                                 data=b'{"username":"admin","password":"__wrong__"}', method="POST")
    req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=15, context=ctx) as r:
            bad_raw, bad_status = r.read().decode(), r.status
    except urllib.error.HTTPError as e:
        bad_raw, bad_status = e.read().decode(), e.code
    except Exception as e:
        bad_raw, bad_status = str(e), -1
    try:
        bad = json.loads(bad_raw)
    except Exception:
        bad = {}
    results["checks"].append({"name": "error-envelope", "status": bad_status,
                              "pass": bad_status == 400 and bad.get("code") == 10004 and
                                      isinstance(bad.get("message"), str),
                              "detail": {"body": bad_raw[:200]}})

    # ② 鉴权守卫（对标自测试 P-02 发现的缺陷回归）：未登录不得读取账号信息
    st_guard, _, rw_guard = request(args.base, "GET", "/account/info", "", ctx)
    results["checks"].append({"name": "auth-guard", "status": st_guard,
                              "pass": st_guard == 401,
                              "detail": {"body": rw_guard[:160]}})

    # ③ 关键静态端点精确断言
    key_checks = [
        ("/account/info", '"menus"'),
        ("/admin/menus", '"dashboard"'),
        ("/branding", '"Next Terminal"'),
        ("/license", '"free"'),
        ("/login-status", '"Logged In"'),
        ("/properties", '"systemName"'),
    ]
    for path, needle in key_checks:
        st, _, rw = request(args.base, "GET", path, cookie, ctx)
        results["checks"].append({"name": "static:" + path, "status": st,
                                  "pass": st == 200 and needle in rw,
                                  "detail": {"body": rw[:160]}})

    # ③ 通用资源 CRUD 往返（写入 probe 组，结束清理）
    st, _, rw = request(args.base, "POST", "/admin/assets", cookie, ctx)
    created = {}
    try:
        created = json.loads(rw)
    except Exception:
        pass
    pid = created.get("id", "")
    st_list, _, rw_list = request(args.base, "GET", "/admin/assets", cookie, ctx)
    st_page, _, rw_page = request(args.base, "GET", "/admin/assets/paging?page=1&size=10", cookie, ctx)
    crud_ok = (st in (200, 201) and bool(pid) and st_list == 200 and
               shape_of(rw_list, st_list) == "array" and st_page == 200 and
               shape_of(rw_page, st_page) == "page")
    results["checks"].append({"name": "resource-crud-parity", "status": st_list, "pass": crud_ok,
                              "detail": {"create": st, "list": shape_of(rw_list, st_list),
                                         "paging": shape_of(rw_page, st_page)}})
    if pid:
        request(args.base, "DELETE", "/admin/assets/" + str(pid), cookie, ctx)

    # ③' 首屏响应形状（2026-12-06 线上白屏缺陷的回归断言）。
    # 判据来自 dashboard-api.ts 的 TypeScript 标注 + DashboardPage.tsx 的实际用法。
    first_screen = {
        "/admin/dashboard/asset-types": "array",
        "/admin/dashboard/v2/date-counter": "array",
        "/admin/dashboard/time-counter": "object",
        "/admin/monitoring/global-status": "object",
        "/admin/menus": "array",
        "/account/info": "object",
        "/properties": "object",
        "/branding": "object",
        "/license": "object",
        "/admin/license": "object",
        "/admin/sessions/paging?pageIndex=1&pageSize=5&status=disconnected": "page",
    }
    shape_bad = []
    for path, want in first_screen.items():
        st, _, rw = request(args.base, "GET", path, cookie, ctx)
        got = shape_of(rw, st)
        if st != 200 or got != want:
            shape_bad.append({"path": path, "status": st, "shape": got, "want": want,
                              "body": rw[:120]})
    results["checks"].append({"name": "first-screen-shapes", "status": 200 if not shape_bad else 500,
                              "pass": not shape_bad,
                              "detail": {"probed": len(first_screen), "mismatched": shape_bad}})

    # ③''' 资源组基类分页差分（C010）：浏览器登录后 DashboardPage 的真实路径是
    # /admin/sessions/paging（group 多段），早期自测误打 /sessions/paging 从未覆盖。
    # 判据来自参照前端 src/api/*.ts 的 super(group) 声明，不允许后端猜段数。
    group_rows, group_bad = [], []
    if GROUPS.exists():
        groups = sorted(json.loads(GROUPS.read_text(encoding="utf-8"))["groups"])
        for g in groups:
            path = "/" + g + "/paging?pageIndex=1&pageSize=5"
            st, _, rw = request(args.base, "GET", path, cookie, ctx)
            got = shape_of(rw, st)
            group_rows.append({"path": path, "status": st, "shape": got})
            if st != 200 or got != "page":
                group_bad.append({"path": path, "status": st, "shape": got, "body": rw[:120]})
    results["group_rows"] = group_rows
    results["checks"].append({"name": "resource-group-parity", "status": 200 if not group_bad else 500,
                              "pass": bool(group_rows) and not group_bad,
                              "detail": {"probed": len(group_rows), "mismatched": group_bad[:12],
                                         "mismatch_total": len(group_bad)}})

    # ③'' 形状表差分：把前端声明的 GET 端点形状逐条与线上比对。
    # 这条把「后端靠关键词猜形状」的整类缺陷纳入回归，而不只覆盖仪表盘三个端点。
    shape_rows, shape_mismatch = [], []
    if SHAPES.exists():
        declared = json.loads(SHAPES.read_text(encoding="utf-8"))["exact_shapes"]
        alias = {"paged": "page", "scalar": "scalar", "null": "null"}
        for key, want in sorted(declared.items()):
            method, path = key.split(" ", 1)
            if method != "GET" or "${" in path or ":p" in path or path == "/logo":
                continue
            st, _, rw = request(args.base, "GET", path, cookie, ctx)
            got = shape_of(rw, st)
            want_norm = alias.get(want, want)
            row = {"path": path, "status": st, "shape": got, "want": want_norm}
            shape_rows.append(row)
            if st != 200 or got != want_norm:
                shape_mismatch.append({**row, "body": rw[:120]})
    results["shape_rows"] = shape_rows
    results["checks"].append({"name": "shape-table-parity", "status": 200 if not shape_mismatch else 500,
                              "pass": not shape_mismatch,
                              "detail": {"probed": len(shape_rows),
                                         "mismatched": shape_mismatch[:12],
                                         "mismatch_total": len(shape_mismatch)}})

    # ④ 全量端点可达性：不允许契约外（40400）、不允许 5xx、
    #    静态 GET 端点不允许业务 404（code 10000「请求的记录不存在」会触发前端全局错误提示）。
    endpoint_rows, bad = [], []
    seen = set()
    for e in inv["endpoints"]:
        method, path = e["method"], concrete(e["path"])
        if path.startswith("/api/"):
            path = path[len("/api"):]
        k = (method, path)
        if k in seen:
            continue
        seen.add(k)
        st, _, rw = request(args.base, method, path, cookie, ctx)
        row = {"method": method, "path": path, "status": st,
               "shape": shape_of(rw, st), "source": e["source"]}
        endpoint_rows.append(row)
        compact = rw.replace(" ", "")
        is_static = "${" not in e["path"] and ":p" not in e["path"]
        if (st == -1 or st >= 500 or '"code":40400' in compact or
                (is_static and method == "GET" and st == 404 and '"code":10000' in compact)):
            bad.append(row)
    results["endpoint_rows"] = endpoint_rows
    results["checks"].append({"name": "endpoint-coverage", "status": 200 if not bad else 500,
                              "pass": not bad,
                              "detail": {"probed": len(endpoint_rows), "bad": bad[:12], "bad_total": len(bad)}})

    passed = sum(1 for c in results["checks"] if c["pass"])
    results["summary"] = {
        "checks_total": len(results["checks"]), "checks_passed": passed,
        "checks_failed": len(results["checks"]) - passed,
        "endpoints_in_contract": inv["total"],
        "endpoints_probed": len(endpoint_rows),
        "endpoints_bad": len(bad),
        "verdict": "PASS" if passed == len(results["checks"]) else "FAIL",
    }
    out = Path(args.output)
    if not out.is_absolute():
        out = ROOT / out
    out.write_text(json.dumps(results, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(results["summary"], ensure_ascii=False, indent=2))
    print("report ->", out)
    return 0 if results["summary"]["verdict"] == "PASS" else 1


if __name__ == "__main__":
    sys.exit(main())
