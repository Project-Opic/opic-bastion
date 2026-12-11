---
title: 架构
linkTitle: 架构
weight: 3
description: 双 SPA、独立通道、契约分发、协议网关与数据模型。
---

## 运行单元

| 单元 | 职责 |
|---|---|
| `techbase` | Go 后端：底座 `/api` + 堡垒机 `/api/bastion` |
| `frontend` | 主 SPA：管理控制台与用户工作台 |
| `frontend/bastion` | 参照前端零改写的独立 Vite 子应用，basename `/bastion` |
| nginx | 托管两个 SPA，`/api` 反代后端，`/bastion/` fallback |

## 请求链路

```text
浏览器 /bastion/ ── nginx ── 堡垒机子应用（next-terminal 前端）
       │
       └─ /api/bastion/* ── techbase（独立 Dispatch）
                              ├─ 静态端点（登录/品牌/菜单/监控…）
                              ├─ 通用实体 Api<T>（bastion schema 真实表）
                              └─ JSONB 兜底（未建模资源组）
                                     │
SSH/Telnet 客户端 ── 协议网关 ── 目标资产
```

## 独立通道

`/api/bastion` 用单一 catch-all 分发，而不是 Gin 参数路由：

- 参照前端有 245 条路径形状，同一层级既有静态段又有通配段；
- Gin 路由树对这种情况会 panic；
- 自分发把形状匹配收进 `internal/api/bastion`，端点是否存在可由契约表直接验收。

契约要点：

| 场景 | 响应 |
|---|---|
| 成功 | 裸数据（对象/数组），不套 `returnInfo` |
| 无内容 | HTTP 204，无响应体 |
| 分页 | `PageData{items,total}` |
| 失败 | 非 2xx + `{message, code}` |
| 错误码 | 56 条中文文案，`errcodes_gen.go` |

## 协议网关

- SSH/Telnet 已按官方语料接入真实协议；
- 终端字节流经 WebSocket 与 xterm.js 渲染；
- 会话建立前校验用户、资产与授权；
- 命令审计按会话记录；
- RDP/VNC/Guacamole 与录像仍为缺口，接口返回明确的未实现状态。

## 数据模型

- 独立 `bastion` schema；迁移 `000020`（以仓库为准）；
- 39/52 资源组使用真实表，13 组保留 `bastion_entities` JSONB 兜底；
- 参照后端 schema 由官方 v3.10.3 实例 `pg_dump --schema-only` 导出（68 表/788 列）；
- 真实表与 JSONB 兜底共享 `Api<T>` 六方法，前端无感。

## 前端集成

- 参照前端 511 个源文件原样复制进 `frontend/bastion/src`；
- 独立 Vite 子项目解决 xterm 5.5 vs 6.0 依赖冲突与 React Router 单根限制；
- 构建产物带 `/bastion/assets/` 前缀；
- 主前端只增加工作台入口，不侵入参照代码。

## 代码结构

| 路径 | 内容 |
|---|---|
| `internal/api/bastion/` | 独立通道、契约分发、静态端点、网关 |
| `internal/api/bastion/routes.go` | catch-all 注册与形状匹配 |
| `internal/api/bastion/contract.go` | 裸数据/204/错误契约 |
| `internal/api/bastion/gateway.go` | SSH/Telnet 网关 |
| `migrations/000020_*` | `bastion` schema |
| `frontend/bastion/` | 参照前端零改写子应用 |
| `porting-bastion/` | 参照锁定、差异、语料与验收 |
| `corpus-bastion/` | 参照侧/实现侧响应语料 |
