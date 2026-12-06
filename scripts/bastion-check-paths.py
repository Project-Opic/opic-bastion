#!/usr/bin/env python3
"""C020 长期门禁：子应用「原生导航」不得再出现未补 /bastion 前缀的根相对路径。

背景：v3.10.3 参照前端是根部署（/access、/terminal-monitor ...），移植后挂在
/bastion/。React Router 的 basename 只接管 <Link>/navigate()，接管不了
window.open / window.location / <a href> / 后端返回的 URL。这类路径会落到
主站 SPA，被 RequireAuth 推到 /login，并清掉共用的 cp_token。

判据（只扫原生导航行，不误伤 Router 的 <Link to='/xxx'>）：
  1. 根相对字面量必须已带 /bastion、/api，或位于 appPath(...) 内；
  2. 静态资源白名单见 ALLOWED_PREFIXES；
  3. 纯变量导航行必须命中 SAFE_VARIABLES（这些变量的来源已逐条审阅）。

用法：python3 scripts/bastion-check-paths.py [--json]
退出码：0 = 无遗漏；1 = 发现遗漏（打印文件:行号）
"""
from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "frontend" / "bastion" / "src"

# 原生导航上下文（Router 的 <Link>/navigate 不在此列，basename 会自动接管）
NAV = re.compile(
    r"window\.open\s*\("
    r"|window\.location\.(?:href|replace|assign)"
    r"|\.location\.(?:href|replace|assign)"
    r"|<a\s[^>]*href\s*="
    r"|href=\s*(?:\{|\"/)"
    r"|iconUrl\s*:|blankVideo\s*:"
)
# 行内根相对字面量（含模板字符串）
LIT = re.compile(r"""['"`](/[^'"`\s<>]*)['"`]""")
# 已经是集成通道的路径
ALLOWED_PREFIXES = ("/bastion", "/api")
# 删除 appPath(...) 包裹的内容后再判断是否还有裸路径
APP_PATH_CALL = re.compile(r"appPath\((?:[^()]|\((?:[^()]|\([^()]*\))*\))*\)")
# 纯变量导航：这些变量的赋值来源已逐条审阅（外部授权 URL、事件传入 URL 等）
SAFE_VARIABLES = (
    "authorizeUrl", "errorUrl", "url", "returnUrl", "accessQuery.data",
    "result.redirectUrl", "result.return_url", "sharer.url", "mustAt",
)


def main() -> int:
    findings: list[dict] = []
    scanned = 0
    nav_lines = 0
    for p in sorted(ROOT.rglob("*")):
        if p.suffix not in (".ts", ".tsx") or not p.is_file():
            continue
        scanned += 1
        for lineno, line in enumerate(p.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
            if not NAV.search(line):
                continue
            nav_lines += 1
            stripped = APP_PATH_CALL.sub("", line)
            for match in LIT.finditer(stripped):
                path = match.group(1)
                if path.startswith("//") or path.startswith(ALLOWED_PREFIXES):
                    continue
                # /api/bastion 等已在 ALLOWED_PREFIXES；此处为真正的遗漏
                findings.append({
                    "file": str(p.relative_to(ROOT.parents[1])),
                    "line": lineno,
                    "path": path,
                    "code": line.strip()[:200],
                })
            # 纯变量导航：确认变量来源在白名单内
            if re.search(r"window\.open\s*\(\s*[A-Za-z_$]", line) and "appPath(" not in line:
                var = re.search(r"window\.open\s*\(\s*([A-Za-z_$][\w.$]*)", line)
                if var and var.group(1) not in SAFE_VARIABLES:
                    findings.append({
                        "file": str(p.relative_to(ROOT.parents[1])),
                        "line": lineno,
                        "path": f"<variable {var.group(1)}>",
                        "code": line.strip()[:200],
                    })

    report = {"scannedFiles": scanned, "navLines": nav_lines, "findings": findings,
              "verdict": "PASS" if not findings else "FAIL"}
    if "--json" in sys.argv:
        print(json.dumps(report, ensure_ascii=False, indent=2))
    else:
        print(f"check-paths: {scanned} files / {nav_lines} native-nav lines / "
              f"{len(findings)} unprefixed → {report['verdict']}")
        for f in findings:
            print(f"  {f['file']}:{f['line']}  {f['path']}\n      {f['code']}")
    return 0 if not findings else 1


if __name__ == "__main__":
    sys.exit(main())
