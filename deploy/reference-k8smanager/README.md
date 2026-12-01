# k8smanager 原始仓库参照实例

对比测试用的**上游原样部署**，不是本仓的移植产物。用来在同一网络里并排比较
`opic-k8smanager`（Go/React 重写）与 `k8smanager`（Django/Vue 原版）的可观察行为。

## 已部署实例

| 项 | 值 |
|---|---|
| URL | https://k8smanager.opic-dev.ccoe.tech |
| 节点 | 55.32.170.141（HA-INFRA，Traefik 所在节点） |
| 镜像 | `registry.opic-dev.ccoe.tech/opic/k8smanager-reference:1b6a1d8` 与 `:latest` |
| 账号 | `admin` / `admin123`（上游 README 默认值） |
| 数据 | 上游仓库自带 `backend/db.sqlite3`（2 个集群、6 台机器示例） |
| 容器 | `k8smanager-ref-app`，卷 `k8smanager-ref_k8smanager-ref-data → /app/data`，`restart: always` |

## 为什么是单容器

上游没有 Dockerfile。它把前端 dist 交给 Django 托管（`backend/urls.py` 的 `frontend_app`
与 `assets/` 路由），因此一个 Daphne 进程就能同时提供 API、WebSocket 与 SPA。

**`DJANGO_DEBUG` 必须为 true**：SPA 与静态资源路由只在 `if settings.DEBUG:` 分支里注册，
关掉 DEBUG 首页会直接 404。这决定了它只能作为内部参照，不能当生产部署模板。

## 构建

```bash
# 1. 取上游源码（提交 1b6a1d8）
git clone https://github.com/liuhaixiao837-collab/k8smanager /tmp/k8smgr-src
cd /tmp/k8smgr-src && git checkout 1b6a1d82ac46b07e71137f18172ec3dfa6ef50c8

# 2. 构建前端 dist
cd front && npm ci && npm run build

# 3. 准备构建上下文（db 先 checkpoint，避免 WAL 未落盘）
cd /tmp/k8smgr-src && mkdir -p /tmp/k8smgr-build
cp -a backend /tmp/k8smgr-build/backend
cp -a front/dist /tmp/k8smgr-build/front-dist
cp -a front/public /tmp/k8smgr-build/front-public
cp backend/db.sqlite3 /tmp/k8smgr-build/db-seed.sqlite3

# 4. 构建镜像（本目录的 Dockerfile 与 entrypoint.sh 一并拷入上下文）
cp deploy/reference-k8smanager/Dockerfile deploy/reference-k8smanager/entrypoint.sh /tmp/k8smgr-build/
cd /tmp/k8smgr-build && docker build --platform linux/amd64 \
  -t registry.opic-dev.ccoe.tech/opic/k8smanager-reference:1b6a1d8 .
```

推送：构建机到私有仓库 TLS 不稳定时，用 `docker save | gzip` → `scp` → 节点 `docker load` → 节点 `docker push`。

## 部署

```bash
# 141 上
mkdir -p /opt/opic/apps/k8smanager-ref && cd /opt/opic/apps/k8smanager-ref
# 放入本目录的 compose.yml 为 docker-compose.yml
docker compose up -d

# Traefik 路由（file provider）
cp deploy/reference-k8smanager/traefik-router.yml \
   /opt/opic/opic-deploy/configs/traefik/dynamic/k8smanager-ref.yml
# file provider 监听目录变化，无需重启 Traefik
```

证书由 HA-INFRA 现有 `fullchain.pem` 提供，SAN 含 `*.opic-dev.ccoe.tech`，无需单独签发。

## 验证

```bash
curl -sk -o /dev/null -w "%{http_code}\n" https://k8smanager.opic-dev.ccoe.tech/
# POST /api/v1/auth/login {"username":"admin","password":"admin123"} → access token
# GET  /api/v1/k8s/clusters、/api/v1/machines/servers、/api/v1/k8s/deploy-options/
```

注意上游路由前缀是 `/api/v1/k8s/clusters`（不是 `/api/v1/clusters`），
版本基线是 `/api/v1/k8s/config/versions`，与移植侧的 `/api/v1/version-baselines` 不同名——对比时按语义映射，不要按路径逐字对照。
