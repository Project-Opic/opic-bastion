---
title: 快速开始
linkTitle: 快速开始
weight: 2
description: >-
  环境准备、迁移、双前端启动与终端验证。
---

## 前置条件

| 工具 / 资源 | 版本 | 用途 |
|---|---|---|
| Go | ≥ 1.27 | 后端 |
| Node.js | ≥ 20 | 主前端 + 堡垒机子应用 |
| PostgreSQL | 16+ | schema `otechbase` + `bastion` |
| SSH 目标机 | 任意 | 验证真实终端 |
| Docker + Compose | 最近版 | 本地依赖栈（可选） |

## 首次启动

### 1. 克隆与依赖

```bash
git clone https://github.com/Project-Opic/opic-bastion.git
cd opic-bastion
go mod download
(cd frontend && npm install)
(cd frontend/bastion && npm install)
cp configs/config.yml configs/config.local.yml
```
### 2. 执行迁移

```bash
make migrate-up
make migrate-status   # 应包含 bastion schema 迁移
```
### 3. 启动后端与主前端

```bash
make dev
cd frontend && npm run dev
```
### 4. 启动堡垒机子应用

```bash
cd frontend/bastion
npm run dev -- --base=/bastion/
```
### 5. 配置资产与授权

1. 登录底座，进入用户工作台 → 堡垒机管理；
2. 新建资产（主机/IP/端口/凭据）；
3. 配置授权策略（用户/角色 + 资产 + 账号）；
4. 打开终端，验证 SSH/Telnet 会话。

## 验证

- `curl -fsS http://localhost:9680/health/live`
- `curl -fsS http://localhost:9680/api/bastion/branding # 裸数据，无 returnInfo`
- `cd frontend/bastion && npm run build # 产物含 /bastion/assets/`
- `go test ./internal/api/bastion/... # 契约与端点覆盖`

## 注意

- 堡垒机子应用必须使用 `basename=/bastion`，否则路由与静态资源 404。
- SSH/Telnet 是真实协议；RDP/VNC 等未实现能力会返回明确缺口，不伪造成功。
- 参照前端源码不要改写；需要适配时加胶水层并登记差异。
