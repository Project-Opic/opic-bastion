#!/usr/bin/env python3
"""把 next-terminal v3.10.3 前端源码接进 opic-bastion 时，仅在「接缝」处改写。

设计要点（见 porting-bastion/00-reference.md §接缝）：
  1. 整个参照前端保持源码级原样，作为独立 Vite 子项目挂到 /bastion/，
     与主应用各自拥有 React 根，避免依赖版本冲突（xterm 5.5 vs 6.0）与双 Router 冲突。
  2. React Router v7 的 createBrowserRouter 支持 basename：所有原有 /xxx 路由与
     navigate('/xxx')、<Link to='/xxx'> 自动落到 /bastion/xxx，无需改写 508 个页面文件。
  3. API 走独立通道 /api/bastion/*，与底座的 returnInfo 包络隔离，
     v3 的裸数据响应契约在此通道内保持等价。
  4. 少量「原生导航」不能被 basename 接管（window.open / window.location /
     <a href> / 后端返回的 URL）。第三轮之前只修了 8 处，导致资产列表「接入」
     按钮拼出 /access?asset=... 被主站 SPA 吞掉、RequireAuth 重定向到 /login。
     C020 起统一由 src/utils/app-path.ts 的 appPath() 补前缀，并用
     scripts/bastion-check-paths.py 作为长期门禁扫描遗漏。

可重复执行：脚本按「替换前字符串」匹配，已改写则跳过并报告。
"""
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1] / "frontend" / "bastion"

# 原生导航的 basename 工具：由脚本生成，属于集成接缝而非参照源码。
APP_PATH_TS = '''/**
 * 集成接缝（C020）：子应用挂载在 /bastion/。
 *
 * React Router 的 basename 只接管 <Link> / navigate() / <Navigate>，
 * 接管不了 window.open / window.location / <a href> 以及后端返回的 URL。
 * 这些路径若不显式补前缀，会落到主站 SPA，被 RequireAuth 推到 /login，
 * 同时清掉共用的 cp_token。所有原生导航必须经 appPath() 转换。
 *
 * 保持行为等价：绝对 URL、协议相对 URL、/api/*、已带 /bastion 前缀的路径
 * 一律原样返回，避免把外部回调地址或后端通道改写掉。
 */
export const APP_BASENAME = '/bastion';

export const appPath = (path: string): string => {
    if (!path) {
        return APP_BASENAME + '/';
    }
    // 非根相对路径、纯查询/片段、绝对 URL、协议相对 URL：保持原样
    if (!path.startsWith('/') || path.startsWith('//')) {
        return path;
    }
    // 后端 API 通道不属于 SPA 路由
    if (path === '/api' || path.startsWith('/api/')) {
        return path;
    }
    if (path === APP_BASENAME
        || path.startsWith(APP_BASENAME + '/')
        || path.startsWith(APP_BASENAME + '?')
        || path.startsWith(APP_BASENAME + '#')) {
        return path;
    }
    return APP_BASENAME + path;
};

/** 判断当前整页 URL 是否位于门户（/x-*）前缀下，供 MFA/OTP 页面分流 */
export const isPortalPath = (): boolean =>
    window.location.pathname.startsWith(APP_BASENAME + '/x-');
'''

SEAMS = {
    # 参照 index.html 由后端模板渲染 {title} 与 window.branding。静态托管到 nginx 后
    # 这两个占位符不会被渲染，且内联脚本被 CSP script-src 'self' 拦截（浏览器控制台报错）。
    # 前端 TS/TSX 全仓无 window.branding 引用（品牌信息走 /branding API），故直接移除。
    "index.html": [
        ("""    <title>{title}</title>

    <script type="application/javascript">
        window.branding = {'':''}
    </script>""",
         """    <title>堡垒机管理 · OPIC 工作台</title>"""),
    ],
    "src/api/core/requests.ts": [
        ("return '/api';", "return '/api/bastion';"),
        ("'wss://' + window.location.host + '/api'", "'wss://' + window.location.host + '/api/bastion'"),
        ("'ws://' + window.location.host + '/api'", "'ws://' + window.location.host + '/api/bastion'"),
        ("new URL('/access-denied', window.location.origin)", "new URL('/bastion/access-denied', window.location.origin)"),
        ("window.location.pathname === '/access-denied'", "window.location.pathname === '/bastion/access-denied'"),
        ('eventEmitter.emit("API:REDIRECT", "/setup")', 'eventEmitter.emit("API:REDIRECT", "/bastion/setup")'),
        # 用户工作台 SSO：携带主应用会话令牌，进入堡垒机子应用免二次登录（C-02）。
        ("        const headers = new Headers(init.headers);\n",
         "        const headers = new Headers(init.headers);\n"
         "        const ssoToken = localStorage.getItem('cp_token');\n"
         "        if (ssoToken) headers.set('Authorization', `Bearer ${ssoToken}`);\n"),
    ],
    "src/App.tsx": [
        ("        children: routes,\n    },\n]);", "        children: routes,\n    },\n], {basename: '/bastion'});"),
        ("window.location.href = '/login';", "window.location.href = '/bastion/login';"),
        # API:REDIRECT 事件的 url 可能来自任意 emit 点，统一补 basename
        ("        window.location.href = url;", "        window.location.href = appPath(url);"),
    ],
    "src/layout/components/LayoutHeader.tsx": [('href="/access', 'href="/bastion/access')],
    "src/layout/hooks/use-user-dropdown-menu.tsx": [
        ("window.location.href = '/login'", "window.location.href = '/bastion/login'"),
        ('href="/swagger/index.html"', 'href="/api/bastion/swagger/index.html"'),
    ],
    "src/layout/UserHeader.tsx": [
        ("window.location.href = '/login'", "window.location.href = '/bastion/login'"),
        ("window.open('/access", "window.open('/bastion/access"),
        ('<a href="/swagger/index.html"', '<a href="/api/bastion/swagger/index.html"'),
    ],
    "src/pages/identity/SetupPage.tsx": [('href="/login', 'href="/bastion/login')],
    "src/pages/account/ChangePassword.tsx": [("window.location.href = '/'", "window.location.href = '/bastion/'")],
    "vite.config.ts": [
        ("    return {\n        plugins: [", "    return {\n        base: '/bastion/',\n        plugins: ["),
        ("        build: {\n            sourcemap: false,", "        build: {\n            outDir: 'dist',\n            sourcemap: false,"),
    ],

    # ------------------------------------------------------------------
    # C020：所有原生导航补 basename（详见 scripts/bastion-check-paths.py）
    # ------------------------------------------------------------------
    "src/pages/assets/AssetPage.tsx": [
        ("return `/standalone-access?assetId=${record.id}&protocol=${protocol}&t=${new Date().getTime()}`;",
         "return appPath(`/standalone-access?assetId=${record.id}&protocol=${protocol}&t=${new Date().getTime()}`);"),
        ("return `/access?asset=${safeEncode(msg)}`;",
         "return appPath(`/access?asset=${safeEncode(msg)}`);"),
    ],
    "src/pages/facade/AssetFacadePage.tsx": [
        ("return `/browser?websiteId=${id}&t=${new Date().getTime()}`;",
         "return appPath(`/browser?websiteId=${id}&t=${new Date().getTime()}`);"),
        ("return `/standalone-access?assetId=${id}&protocol=${protocol}&t=${new Date().getTime()}`;",
         "return appPath(`/standalone-access?assetId=${id}&protocol=${protocol}&t=${new Date().getTime()}`);"),
        ("return `/access?asset=${safeEncode(msg)}`;",
         "return appPath(`/access?asset=${safeEncode(msg)}`);"),
    ],
    "src/pages/assets/WebsitePage.tsx": [
        ("window.open(url, '_blank');", "window.open(appPath(url), '_blank');"),
    ],
    "src/pages/audit/OfflineSessionPage.tsx": [
        ("window.open(`/terminal-playback?sessionId=${record.id}`, '_blank');",
         "window.open(appPath(`/terminal-playback?sessionId=${record.id}`), '_blank');"),
        ("window.open(`/graphics-playback?sessionId=${record.id}`, '_blank');",
         "window.open(appPath(`/graphics-playback?sessionId=${record.id}`), '_blank');"),
        ("window.open(`/video-playback?sessionId=${record.id}`, '_blank');",
         "window.open(appPath(`/video-playback?sessionId=${record.id}`), '_blank');"),
    ],
    "src/pages/audit/OnlineSessionPage.tsx": [
        ("window.open(`/terminal-monitor?sessionId=${record.id}`, '_blank')",
         "window.open(appPath(`/terminal-monitor?sessionId=${record.id}`), '_blank')"),
        ("window.open(`/graphics-monitor?sessionId=${record.id}`, '_blank')",
         "window.open(appPath(`/graphics-monitor?sessionId=${record.id}`), '_blank')"),
    ],
    "src/pages/audit/ExecCommandLogPage.tsx": [
        ("window.open(url, '_blank')", "window.open(appPath(url), '_blank')"),
    ],
    "src/pages/identity/AccessDeniedPage.tsx": [
        ("window.location.replace('/login');", "window.location.replace(appPath('/login'));"),
        ("window.location.replace(returnPath)", "window.location.replace(appPath(returnPath))"),
    ],
    "src/pages/account/MultiFactorAuthentication.tsx": [
        ("<Button onClick={() => window.location.href = window.location.pathname.startsWith('/x-') ? '/x-info' : '/info'}>",
         "<Button onClick={() => window.location.href = appPath(isPortalPath() ? '/x-info' : '/info')}>"),
        ("onClick={() => window.location.href = `${window.location.pathname.startsWith('/x-') ? '/x-info' : '/info'}?activeKey=otp`}",
         "onClick={() => window.location.href = appPath(`${isPortalPath() ? '/x-info' : '/info'}?activeKey=otp`)}"),
        ("onClick={() => window.location.href = `${window.location.pathname.startsWith('/x-') ? '/x-info' : '/info'}?activeKey=passkey`}",
         "onClick={() => window.location.href = appPath(`${isPortalPath() ? '/x-info' : '/info'}?activeKey=passkey`)}"),
    ],
    "src/layout/UserLayout.tsx": [
        ("let mustAt = '/x-info?activeKey=otp';", "let mustAt = appPath('/x-info?activeKey=otp');"),
        ("let mustAt = '/x-info?activeKey=change-password';", "let mustAt = appPath('/x-info?activeKey=change-password');"),
    ],
    "src/layout/hooks/use-manager-event-listeners.ts": [
        ("const mustAt = '/info?activeKey=otp';", "const mustAt = appPath('/info?activeKey=otp');"),
        ("const mustAt = '/info?activeKey=change-password';", "const mustAt = appPath('/info?activeKey=change-password');"),
    ],
    "src/pages/account/LoginPage.tsx": [
        ("window.location.href = returnUrl;", "window.location.href = appPath(returnUrl);"),
    ],
    "src/pages/access/BrowserPage.tsx": [
        ("window.location.replace(accessQuery.data);", "window.location.replace(appPath(accessQuery.data));"),
    ],
    "src/pages/access/AssetAuthorizationPage.tsx": [
        ("window.location.replace(result.redirectUrl)", "window.location.replace(appPath(result.redirectUrl))"),
    ],
    "src/pages/account/OAuthConsent.tsx": [
        ("window.location.replace(result.redirectUrl);", "window.location.replace(appPath(result.redirectUrl));"),
    ],
    "src/pages/account/OidcServerConsent.tsx": [
        ("window.location.replace(result.return_url);", "window.location.replace(appPath(result.return_url));"),
        ("window.location.replace(errorUrl.toString());", "window.location.replace(appPath(errorUrl.toString()));"),
    ],
    "src/pages/access/SessionSharerModal.tsx": [
        ("new URL(sharer.url, window.location.origin)", "new URL(appPath(sharer.url), window.location.origin)"),
    ],
    "src/pages/access/components/AccessHeader.tsx": [
        ("href={'/'} target={'_blank'}", "href={appPath('/')} target={'_blank'}"),
    ],
    "src/pages/agent/AgentAccess.tsx": [
        ("`${origin}/api`", "`${origin}/api/bastion`"),
        ("`${origin}/swagger/doc.json`", "`${origin}/api/bastion/swagger/doc.json`"),
        ('<Button href="/swagger/index.html"', '<Button href="/api/bastion/swagger/index.html"'),
    ],
    # plyr 静态资源随子应用产物发布在 /bastion/plyr/，不能以站点根引用（否则被主站 SPA 吞）
    "src/pages/access/VideoPlayback.tsx": [
        ("iconUrl: '/plyr/plyr.svg'", "iconUrl: appPath('/plyr/plyr.svg')"),
        ("blankVideo: '/plyr/blank.mp4'", "blankVideo: appPath('/plyr/blank.mp4')"),
    ],
}

# 需要注入 appPath / isPortalPath import 的文件（按实际用到的符号自动选择）。
NEEDS_APP_PATH = {rel for rel in SEAMS if rel.startswith("src/")} - {
    "src/api/core/requests.ts",
    "src/layout/components/LayoutHeader.tsx",
    "src/pages/identity/SetupPage.tsx",
    "src/pages/account/ChangePassword.tsx",
    "src/layout/hooks/use-user-dropdown-menu.tsx",
}


def main() -> int:
    changed, skipped, missing = 0, 0, []

    # 1) 生成本次集成新增的 basename 工具（幂等）
    app_path_file = ROOT / "src" / "utils" / "app-path.ts"
    if not app_path_file.exists() or app_path_file.read_text(encoding="utf-8") != APP_PATH_TS:
        app_path_file.parent.mkdir(parents=True, exist_ok=True)
        app_path_file.write_text(APP_PATH_TS, encoding="utf-8")
        changed += 1
        print("  generated src/utils/app-path.ts")
    else:
        skipped += 1

    for rel, pairs in SEAMS.items():
        p = ROOT / rel
        if not p.exists():
            missing.append(rel)
            continue
        text = original = p.read_text(encoding="utf-8")
        for old, new in pairs:
            if new in text:
                skipped += 1
                continue
            if old not in text:
                missing.append(f"{rel} :: {old[:70]!r}")
                continue
            text = text.replace(old, new)
        # 2) 注入 import：使用到 appPath/isPortalPath 的文件统一补一行
        if rel in NEEDS_APP_PATH and ("appPath(" in text or "isPortalPath(" in text):
            if "utils/app-path" not in text:
                symbols = "appPath, isPortalPath" if "isPortalPath(" in text else "appPath"
                text = f"import {{{symbols}}} from '@/utils/app-path';\n" + text
        if text != original:
            p.write_text(text, encoding="utf-8")
            changed += 1
            print(f"  patched {rel}")
    print(f"seams: {changed} files patched, {skipped} already applied")
    if missing:
        print("MISSING (needs manual review):")
        for m in missing:
            print("  -", m)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
