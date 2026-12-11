---
title: FAQ
linkTitle: FAQ
weight: 9
description: >-
  常见问题与实战踩坑速查。
---

### 为什么不直接把堡垒机接口并入底座 `/api`？

底座 204 个端点使用 `returnInfo` 信封，是 A 层回归的硬约束；next-terminal 前端要求裸数据、204 与 `{message,code}`。独立通道让两套契约互不污染。

### 为什么前端要单独一个 Vite 子应用？

xterm 5.5 与 6.0 依赖冲突，且 React Router 单根限制无法在同一个应用里挂两套路由。独立子应用 + basename `/bastion` 是最小侵入方案。

### 参照前端真的零改写吗？

源码级零改写，511 个文件原样复制；适配放在胶水层、nginx 与后端契约，差异登记在 `porting-bastion/differences.jsonl`。

### SSH 终端是真实的吗？

是。SSH/Telnet 走真实协议网关，前端 xterm.js 渲染；RDP/VNC/Guacamole 与录像仍是明确缺口。

### 为什么有的资源组用 JSONB？

参照后端闭源，13 组资源的多表结构不可得；先用 `bastion_entities` JSONB 兜底保证 CRUD 可用，后续按规格升级为真实表。

### 错误码为什么有 56 条？

对齐参照前端 `locales/zh-CN.json` 的中文文案；未知码回退到通用提示。

### 能接 OIDC/LDAP 吗？

当前是缺口，已预留接缝；接入前不会宣称支持。生产可先用底座账号体系。

### 升级 next-terminal 参照版本怎么办？

先锁定新 tag、重录语料、跑端点与形状对比，再按差异逐项适配；不要直接替换前端源码。
