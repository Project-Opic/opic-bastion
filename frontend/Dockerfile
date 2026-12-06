# 前端镜像：主应用 SPA + 堡垒机管理独立 SPA（next-terminal v3.10.3 移植）
# 两个 SPA 各自 React 根，避免依赖版本冲突（xterm 5.5 vs 6.0）与双 Router 冲突；
# nginx 按 /bastion/ 前缀分流。主应用在本阶段构建，子应用用本地已验证的 dist。
FROM node:24-alpine AS builder
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --registry=https://registry.npmmirror.com || npm install --registry=https://registry.npmmirror.com
COPY . .
RUN npm run build

# 堡垒机子应用产物由构建机本地产出后随源码同步（19 MB），服务器侧不再重装 450 个 npm 包：
# 构建机本地 npm run build（含 tsc 全量类型检查）EXIT=0，类型检查无需降级（T002 已实测收口）；
# 服务器侧不重装依赖，避免生产无外网时依赖不可得（T004）。
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /src/dist /usr/share/nginx/html
COPY bastion/dist /usr/share/nginx/html/bastion
EXPOSE 80
