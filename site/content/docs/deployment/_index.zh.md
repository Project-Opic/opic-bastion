---
title: 部署指南
linkTitle: 部署指南
weight: 4
description: >-
  构建、部署、迁移与回滚的完整路径。
---

## 构建矩阵

| 产物 | 命令 | 说明 |
|---|---|---|
| 后端二进制 | `make build` | `bin/techbase` |
| 主前端 | `cd frontend && npm run build` | `frontend/dist` |
| 堡垒机前端 | `cd frontend/bastion && npm run build` | `frontend/bastion/dist` |
| 后端镜像 | `make docker-build` | compose 服务 |
| 生产部署 | `make deploy-prod` | 双 builder 镜像 + compose |

## 部署步骤

### 1. 生产 compose

```text
opic-net
  techbase    Gin :9680（otechbase + bastion）
  frontend    nginx：主 SPA + /bastion/ 子应用
入口 Traefik  techbase.<domain>
```
### 2. 双前端构建

Dockerfile 使用两个 builder：主前端与堡垒机子应用分别构建，产物放入 nginx 不同目录。
nginx 配置 `/bastion/` 的 history fallback，确保刷新不 404。
### 3. 迁移与种子

启动自动执行迁移；`bastion` schema 与真实表由迁移创建，菜单与权限由底座种子导入。
首次部署后核对工作台入口与角色授权。
### 4. 生产验收

- 底座 204 个端点 A 层回归；
- `/api/bastion` 256 条端点无 404/5xx；
- 11 条首屏形状断言通过；
- SSH/Telnet 真终端可登录；
- 未实现能力返回明确状态。

## 升级与回滚

- 应用回滚：恢复上一版镜像 tag；双前端需同版本回退。
- 迁移回滚：`bastion` schema 独立，可先停用入口再回退；先备份。
- 契约回滚：`/api/bastion` 与底座 `/api` 解耦，可独立回退。
- 回滚后重跑 A 层回归与堡垒机首屏冒烟。

## 注意事项

- 两个前端必须同批部署，避免主 SPA 入口指向不存在的子应用资源。
- `/bastion` 子路径不能在 nginx 去掉前缀，否则前端路由错位。
- 生产只允许受控镜像；参照前端源码与构建产物需可追溯。
