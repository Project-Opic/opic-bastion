---
title: 参考手册
linkTitle: 参考手册
weight: 6
description: >-
  API、配置、命令与错误码速查。
---

## API 概览

堡垒机接口走独立 `/api/bastion` 通道：成功返回裸数据，204 无响应体，失败返回
非 2xx + `{message, code}`；不要套底座 `returnInfo` 信封。

| 分组 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| 登录/账号 | `/api/bastion/login、/account` | 公开/令牌 | 登录、当前账号 |
| 品牌/许可证 | `/api/bastion/branding、/license` | 公开/令牌 | 版本与授权 |
| 资产 | `/api/bastion/assets` | JWT | 主机/数据库/K8s 资产 |
| 凭据 | `/api/bastion/credentials` | JWT + 权限 | 密码/私钥托管 |
| 授权 | `/api/bastion/authorised` | JWT + 权限 | 用户/角色/资产授权 |
| 会话 | `/api/bastion/sessions` | JWT + 权限 | 在线/历史会话 |
| 审计 | `/api/bastion/audit` | JWT + 权限 | 操作与命令审计 |
| 网关 | `/api/bastion/gateway/*` | JWT | SSH/Telnet 连接 |
| 设置 | `/api/bastion/sysconf` | JWT + 管理员 | 系统配置 |
| 监控 | `/api/bastion/monitor` | JWT + 权限 | 运行指标 |
| 菜单 | `/api/bastion/menu` | JWT | 10 组工作台菜单 |
| Swagger | `/api/bastion/swagger/doc.json` | JWT | 245 条路径形状 |

## 配置项

| 键 | 默认值 | 说明 |
|---|---|---|
| `SERVER_PORT` | `9680` | 后端端口 |
| `PG_HOST / PG_PORT` | `127.0.0.1 / 5433` | PostgreSQL |
| `DB_NAME` | `opicdb` | 数据库 |
| `DB_SCHEMA` | `otechbase` | 底座 schema |
| `BASTION_SCHEMA` | `bastion` | 堡垒机 schema |
| `JWT_SECRET` | `（生成）` | 必须覆盖默认值 |
| `BASTION_BASE_PATH` | `/bastion/` | 前端子路径 |
| `SSH_GATEWAY_ENABLED` | `true` | SSH/Telnet 网关开关 |

## 常用命令

| 命令 | 说明 |
|---|---|
| `make dev` | 本地后端 |
| `cd frontend && npm run dev` | 主前端 |
| `cd frontend/bastion && npm run dev -- --base=/bastion/` | 堡垒机前端 |
| `make migrate-up` | 迁移 |
| `go test ./internal/api/bastion/...` | 契约与端点测试 |
| `python3 scripts/bastion-parity.py` | 在线端点对标（如提供） |

## 错误码

| 码 | 含义 | 处置 |
|---|---|---|
| `204` | 成功无内容 | — |
| `400 + code` | 请求错误 | 按 message 修正 |
| `401` | 未认证 | 重新登录 |
| `403` | 拒绝访问 | 核对授权策略 |
| `10010` | 访问拒绝（参照错误码） | 检查权限与会话 |
| `404` | 端点/资源不存在 | 核对路径与资产 |
| `500` | 未预期错误 | 查服务日志 |

## 目录结构

```text
internal/api/bastion/      独立通道与契约
  routes.go                catch-all 分发
  contract.go              裸数据/204/错误
  gateway.go               SSH/Telnet 网关
  special.go               静态端点
migrations/                000020 bastion schema
frontend/                  主 SPA
frontend/bastion/          参照前端零改写字应用
porting-bastion/           参照锁定/差异/验收
corpus-bastion/            响应语料
docs/                      底座文档
site/                      OINK 文档站
```
