/**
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
