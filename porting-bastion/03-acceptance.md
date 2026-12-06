# 验收账（第三本账）

验收时间：2026-12-05 首轮，**2026-12-06 第二轮（真实 schema + 同版本参照语料）**、**第三轮（列级默认值校正 + 73 页逐页自测 + 真实 SSH 网关）**、**第四轮（C020 原生导航 basename 收口 + 资产「接入」按钮路径回归）**；部署目标：`192.168.3.200` / `https://techbase.opic-ai.ccoe.tech`（Traefik websecure）。
服务端参照实例：**官方 v3.10.3** 隔离部署于 `192.168.3.200:18088`（`/opt/next-terminal-v3`），与锁定前端 tag 同版。
参照物：`a43c7d83519bd9af3a80e3769f96e178aff9d29c`（v3.10.3），动工前 `reference_lock.py check` = OK（dirty 0）。

## 1. 构建

| 项 | 命令 | 结果 |
|---|---|---|
| Go 全量编译 | `GOTOOLCHAIN=auto go build ./...` | **0 错误 / 0 警告** |
| Go 单元与行为测试 | `go test ./... -count=1` | **全仓通过**；`internal/api/bastion` **21/21**（第三轮新增 8 项：列级默认值 ×5、WS 帧 ×2、会话形状 ×1） |
| 主前端 | `tsc -b && vite build` | 通过，3451 modules，dist 2.7 MB |
| 堡垒机子应用 | `npm run build`（含 `tsc -b` 全量类型检查） | **EXIT=0，类型检查全通过、无需降级**；资源前缀 `/bastion/assets/`（T002 由假设收口为已解决） |
| 响应形状表 | `python3 scripts/bastion-gen-shapes.py` | 137 条模板形状 / 79 条精确形状 / 49 条路径接管，证据见 `response-shapes.json` |
| 资源组表 | `python3 scripts/bastion-gen-groups.py` | 52 条（多段 48 条），证据见 `api-resource-groups.json` |
| 浏览器登录后渲染 | `node scripts/bastion-browser-test.js` | 系统 Chrome + Playwright 真实登录，`verdict.ok=true`（证据 `browser-parity.json`） |
| 生产后端镜像 | `docker build --network host -t .../techbase:latest .` | 通过 |
| 生产前端镜像 | `docker build --network host -t .../techbase-frontend:latest ./frontend` | 通过，含主应用 + 子应用两套产物 |
| 生产部署 | `make deploy-prod` | 五轮均 `EXIT=0`；`opic-techbase-app` healthy，第三轮同时重建 frontend（CSP 放行 WASM） |
| 生产迁移 | goose | **当前版本 20**（`000020_bastion_real_schema.sql` 已执行），`bastion` schema **68 表 / 237 索引** + `bastion_entities` 兜底表 |
| 列级默认值生成 | `python3 scripts/bastion-gen-entity-defaults.py` | 39 组的真实列零值 + 1 组产品语义默认 → `defaults_gen.go`，读写两侧共用（C017） |
| 静态端点语料生成 | `python3 scripts/bastion-gen-static-shapes.py` | 官方实例 13 端点 → `static_shapes_gen.go`（运行时指标归零） |
| 真实 SSH 网关 | `gateway.go`（RFC6455 + `x/crypto/ssh`） | `POST /portal/sessions` → `bastion.session` → WS `/access/terminal` → 10.26.8.51:22 PTY |
| 逐页浏览器自测 | `node scripts/bastion-menu-test.js` | **73/73 PASS**（`menu-page-parity.json`） |
| SSH 端到端 | `node scripts/bastion-ssh-e2e.js` | `ssh-e2e.json` verdict.ok=true：hostname/whoami 远端回显 |
| 原生导航 basename 门禁 | `python3 scripts/bastion-check-paths.py` | **PASS**：442 文件 / 68 行原生导航 / **0 处未补前缀**（C020） |
| 资产「接入」按钮路径 | `node scripts/bastion-asset-access-button.js` | 修复前 `asset-access-before.json` ok=false（跳 `/login`）；修复后 `asset-access-button.json` **ok=true**，会话 201 + 真实 SSH 提示符 |
| nginx 纵深兜底 | `frontend/nginx.conf` | 18 个子应用专属路径 301 到 `/bastion$request_uri`；`absolute_redirect off` 保持相对 Location，实测 `location: /bastion/access?asset=x`，无 HTTPS 降级 |
| 完整 UI 路径 | `node scripts/bastion-access-ssh.js` | `access-ssh.json` verdict.ok=true：资产树双击 → 会话 → 终端提示符 |
| 真实 schema 迁移生成 | `python3 scripts/bastion-gen-schema.py` | 68 `CREATE TABLE` + 169 `CREATE INDEX`，`public.` → `bastion.`；**PG16 临时库 `bastion_ddl_test` 试跑通过**（68 表 / 237 索引）后才上生产 |
| 真实表路由 | `tables_gen.go` + `realstore.go` | 39/52 资源组 → 真实表；13 组保留 JSONB 兜底 |
| 参照侧语料录制 | 官方实例 `/setup` + 登录，22 端点 | `corpus-bastion/reference-v3.10.3/`；`/api/branding` 回报 `"version":"v3.10.3"` |
| 参照形状模板 | `python3 scripts/bastion-gen-corpus-shapes.py` | 7 个模板 → `corpus_shapes_gen.go`（运行时指标递归零值化） |
| 生产部署（第二轮） | `make deploy-prod` | EXIT=0；`opic-techbase-app` healthy，goose v20 |

附带验证：移植/生成脚本 `py_compile` 与 6 个 Node 自测脚本 `node --check` 全通过；差异台账 `lint` 通过（**28 条**五要素齐全）；`reference_lock.py check` OK（a43c7d8 未漂移）。

## 2. 测试

| 项目 | 总数 | 通过 | 失败 | 跳过 |
|---|---|---|---|---|
| Go 行为基线测试（全包） | **21** | **21** | 0 | 0（第三轮新增 8 项：列级默认值 ×5、WS 帧 ×2、会话形状 ×1） |
| 线上对标精确断言（`bastion-parity.py`） | 14 | 14 | 0 | 0 |
| 参照/实现形状差分（`bastion-corpus-verify.py`） | **22** | **22**（0 形状不匹配） | 0 | 0（match 5 / data_only 14 / implementation_superset 3，见 C016） |
| 真实表 CRUD 落库实证 | 4 | 4 | 0 | 0（create → `bastion.asset` 1 行、JSONB 兜底 0 行；getById / paging 读回；delete 204 归零） |
| 真实 DB schema 对象核验 | 68 表 / 237 索引 | 68 / 237 | 0 | 0（生产 `opicdb` 的 `bastion` schema） |
| 线上响应形状差分（`shape-table-parity`） | 49 | 49 | 0 | 0 |
| 线上资源组分页差分（`resource-group-parity`） | 52 | 52 | 0 | 0 |
| 浏览器登录后渲染断言（`browser-parity.json`） | 4 | 4 | 0 | 0 |
| 逐菜单逐页面渲染（`menu-page-parity.json`） | **73** | **73** | 0 | 0（9 页有预期 404，见 C019） |
| 真实 UI 新建资产（`asset-repro.json`） | 6 | 6 | 0 | 0（drawer / 提交 / 列表出现 / 无白屏 / 清理 204） |
| SSH 端到端（`ssh-e2e.json`） | 6 | 6 | 0 | 0（会话 / WS / hostname / echo / 终端页 / 远端文本） |
| 原生导航静态门禁（C020） | 68 | 68 | 0 | 0（442 个源文件中 68 行原生导航，0 处缺 `/bastion` 前缀） |
| 资产「接入」按钮路径（`asset-access-button.json`） | 14 | 14 | 0 | 0（含直达 `/bastion/access?asset=`、无裸 `/access` 文档、会话 201、终端、远端 hostname/whoami） |
| 完整 UI 路径（`access-ssh.json`） | 8 | 8 | 0 | 0（树 / 双击 / 会话 / 终端 / WS 帧 / 主机名 / 用户 / 无异常） |
| 参照端点契约（去重后实际探测） | 247 | 247 | 0 | 0 |
| 参照端点原始清单 | 256 | — | — | 由 247 条去重路径覆盖（模板变量展开后合并） |
| 中文业务错误码 | 56 | 56 | 0 | 0 |
| 前端源文件 | 511 | 511 | 0 | 0（源码集合逐文件比对一致） |

跳过项说明：无平台相关跳过。上游 9 个前端测试文件随源码保留在 `frontend/bastion/tests/`，本次未在 CI 中单独执行（由 Go 侧行为级测试与线上契约断言替代，见 `01-baseline.md`）。

## 3. 公开 API 审计

| 项 | 数量 |
|---|---|
| 参照 API 客户端 | 65（`src/api/*.ts`） |
| 参照 REST 端点 | 256（`endpoint-inventory.json`） |
| Gin 可分发路径形状 | 245 |
| 本实现公开通道 | `/api/bastion`（单一 catch-all + 自分发，245 形状全覆盖） |
| 特化端点（真实语义） | 44 |
| 通用资源 CRUD | `Api<T>` 六方法（全实体组） |
| 底座既有 `/api` 端点 | 204，**零改动**（独立通道隔离，C001） |

线上验证 `/`、`/health/live`、`/api/auth/mode`、`/bastion/`、`/api/bastion/login-status` 均 200；子应用 JS 资源 200（885,872 字节）。签名差异与运行时差异见 `02-differences.md`。

## 4. 协议锁定

- [x] 成功响应为裸数据；204 无响应体；分页 `{items,total}`（`TestResourceCRUDParity` + 线上 `resource-crud-parity`）
- [x] 失败响应 `{message:string, code:number}` + HTTP 非 2xx；56 条中文文案逐字对齐（`TestErrorCodesFromReference` + `error-envelope`）
- [x] 端点可达性：245 形状全部命中，无 `40400`、无 5xx、静态 GET 无业务 404（`TestEndpointCoverage` + `endpoint-coverage`）
- [x] 响应形状：首屏 11 条 + 形状表 49 条逐条与前端 TypeScript 标注对齐（`TestFirstScreenResponseShapes` / `first-screen-shapes` / `shape-table-parity`）
- [x] 资源组：52 条 `super(group)` 声明逐组验证 `getPaging` 返回 `PageData{items,total}`（`TestResourceGroupPagingParity` / `resource-group-parity`）
- [x] 浏览器级登录后渲染：真实 Chrome 登录进 `/bastion/dashboard` 完整出图，无 `Unexpected Application Error` / `TypeError`（`bastion-browser-test.js`）
- [x] 鉴权守卫：未登录访问 `/account/info` 返回 401（`auth-guard`）
- [x] 真实 schema：68 表 / 788 列 / 237 索引按官方 DDL 落地，39 组 CRUD 走真实表（`TestRealTableRoutes` + 线上 `bastion.asset` 落库实证）
- [x] 参照侧语料：22 个端点形状与官方 v3.10.3 实例逐条差分，**0 形状不匹配**（`corpus-parity.json`）
- [x] 编码与行尾：Go `encoding/json` 输出 UTF-8；`diff_corpus.py` 的归一化策略适用于后续语料
- [ ] 跨语言数字范围 ±(2^53−1)：本移植实体 ID 为字符串、时间戳为 int64 毫秒，无 JS Number 反序列化路径；仍列为待复核项

## 5. 端到端

- [x] 容器内：生产 Docker 镜像构建 + `docker compose up -d`，后端 healthy
- [x] 跨传输：浏览器 HTTP（工作台 → `/bastion/`）、Traefik `/api` 分流到后端、`/api/bastion` 通道
- [x] 跨平台：构建机 macOS/arm64 产出静态子应用，服务器 Linux/amd64 托管；Go 二进制服务器侧编译
- [x] WebSocket 协议网关（SSH/Telnet 面）：E002 已由 `gateway.go` 真实网关收口；图形协议/录像/远程文件系统仍为 E005 缺口
- [ ] 外部身份与通知：真实缺口 E003

## 6. 对标自测试发现并修复的项

| 编号 | 现象 | 定性 | 处置 |
|---|---|---|---|
| P-01 | 首轮 11 项断言中 3 项失败（login / login-status / CRUD），根因是 parity 脚本的 POST 固定发 `{}`，没带登录凭据 | 测试脚本缺陷 | `request()` 增加 payload 参数，登录传 `{username,password}` |
| P-02 | 首轮发现未携带 Cookie 也能读取 `/account/info`、`/admin/menus`、`/properties`——会话校验排在特化端点之后 | **实现真实缺陷**（鉴权绕过） | `Dispatch` 把会话校验提到所有数据端点之前；`/swagger/*` 显式列为公开；新增 `auth-guard` 回归断言；本地 6/6 复测 + 重新部署 |

| P-03 | 2026-12-06 老板反馈 `/bastion` 报错。根因：`/admin/dashboard/*` 三端点共用 `handleDashboardStats` 返回对象，而 `DashboardPage.tsx:89` 的 `assetTypesQuery.data.map(...)` 与 `:186` 的 `<AreaChart data=...>` 期望数组，根路由一挂载即 `TypeError` 白屏；伴随 `/logo` 返回 `[]` 且未登录 401、`/admin/license` 误返 404、控制台 CSP 拦内联脚本 | **实现真实缺陷**（响应形状与前端契约不符） | 新增 `bastion-gen-shapes.py` 从 65 个 API 客户端的 TypeScript 标注生成形状表；Go 侧 `stub`/`forcedShapes`/`declaredShapes` 查表返回；仪表盘三条改为数组 / TimeCounter 全字段；`/logo` 返回内置 SVG 并公开；HTML 接缝移除 `{title}` 与内联 `window.branding`；本地 8/8 + 线上 13/13 复测 |
| P-04 | 新增的 `shape-table-parity` 检查首跑 26 条不匹配，暴露 ①形状生成器 `as T` 跨语句误匹配 ②契约生成器把 `${this.group}` 当单段变量，导致 `/admin/assets/tags` 等 3 段真实路径返回 `40400` ③两个接口 interface 类型被误返回数组 ④我给 `/overview/*` 写的 4 条覆盖缺前端证据 | **测试口径与生成器缺陷** | 括号配对提取 `as T`；生成 `declaredShapes` 精确接管多段路径；按 `AIModelOptions` / `HTTPProxyPages` 定义改正两个端点；删除无证据的 4 条覆盖（前端全仓无调用点），不猜形状 |

| P-05 | 2026-12-06 老板第二次反馈：`/bastion` 登录后报 `Unexpected Application Error! Cannot read properties of undefined (reading 'map')`（`DashboardPage-Dpw0E82F.js:2:8688`）。浏览器真实登录复现：`/api/bastion/admin/sessions/paging?...` 返回 `[]`（200），`DashboardPage.tsx:297` 的 `sessionQuery.data?.items.map(...)` 崩溃。根因是 `sessionApi` 的 group 为多段 `admin/sessions`，而后端 `handleResource` 只认 1/2 段，3 段路径落空后被 stub 接管；同时自测一直误打单段 `/sessions/paging`，从未覆盖真实请求 | **实现真实缺陷 + 测试口径缺陷** | 按参照前端 `super(group)` 声明生成 52 条资源组表（多段 48 条），`handleResource` 改为整串匹配任意段数；首屏断言与 CRUD 往返改用真实 group，新增 `resource-group-parity`；补浏览器级登录门禁；顺带把浏览器抓到的 `/admin/properties/latest-version`、`/client-ips` 两条 404 按 TypeScript 声明补齐。修复前浏览器复现 `hasUnexpectedError=true` 与 `[]` 响应（当时脚本尚无 verdict 门禁），修复后新增门禁并得 `verdict.ok=true`；本地 9/9 + 线上 14/14 |

| P-06 | 2026-12-06 第二轮：按官方文档隔离部署同版本官方后端后，首次取得真实 schema 与参照语料，暴露 ① `/admin/license` 被 C007 误判为数组（前端 `license-api.ts:39` 明确 `as License`）② `/admin/menus` 用 account/info 的扁平权限清单代替 `TreeNode[]` 树 ③ `monitoring/overview` 与 `global-status` 共用 handler 且缺 10 个键 ④ `branding` 缺 `version/icp/debug` ⑤ `setup-status` 键错误 ⑥ `/license` 与 `/admin/license` 共用 handler | **实现真实缺陷（6 处响应形状）**，且此前 `bastion_test.go` / `parity.py` 的 3 处 `array` 断言把错误口径固化了 | 新增 `bastion-gen-corpus-shapes.py` 从参照语料生成 7 个模板；specialHandlers 精确接管；形状生成器 `OVERRIDES` 由 array 改 object、`FORCED` 清空；测试与 parity 断言同步重对齐；`TestFirstScreenResponseShapes` 的 paged 判据改为 `items+total` 同时存在（避免把 global-status 的 `items` 误判）。修复后形状差分 0 不匹配 |

| P-07 | 2026-12-06 第三轮：老板反馈 `/bastion/asset` 创建资产报错，要求以官方实例 schema 校正后端、逐菜单逐页自测，并以 SSH 登录 10.26.8.51 收口。真实浏览器复现为**整页白屏** `Cannot read properties of undefined (reading 'toUpperCase')`（AssetPage.tsx:387）：`bastion.asset` 两条缺 `protocol` 的脏行在 `rowToEntity` 里 NULL 列被丢弃，而官方实例同场景返回 `""`；逐页自测另暴露 `/access` 的 `o.forEach is not a function`（树端点返回 `{}`）、`/terminal-playback` 的 WASM 被 CSP 拦、13 个静态端点 404、UI 双击缺 `/portal/access-require-mfa` | **实现真实缺陷（形状/默认值/端点覆盖）** | C017 用真实 schema 生成列级默认值并统一读写两侧；C018 录 13 端点语料生成静态模板、动态构造资产树、CSP 加 `wasm-unsafe-eval`、补 MFA 端点；E002 实现真实 SSH 网关；备份后清理 6 行自测脏数据。最终 73/73 页面 PASS、UI 新建资产成功、完整路径 SSH 登录 10.26.8.51 成功 |
| P-08 | 2026-12-06 第四轮：老板反馈资产「接入」没有打开 SSH 登录，而是错误跳到 `https://techbase.opic-ai.ccoe.tech/login`。修复前真实浏览器复现：按钮发出裸 `/access?asset=...` 主文档请求，被主站 SPA 兜底后通配路由先回 `/`、`RequireAuth` 再推到 `/login`；全程无会话、无终端。根因是 `createBrowserRouter` 的 basename 只接管 `Link` / `navigate`，接管不了 `window.open` / `window.location` / `a href`；首轮只手工改了 8 处接缝，且既有自测只覆盖 `/bastion/access` 资产树双击，从未覆盖资产列表「接入」按钮 | **实现真实缺陷 + 测试覆盖盲区** | C020：新增 `appPath` / `isPortalPath` 工具，由 `bastion-apply-seams.py` 幂等打 24 处接缝统一补 `/bastion`；nginx 对 18 个子应用专属路径加 301 兜底并用 `absolute_redirect off` 防 HTTPS 降级；主站 401 拦截器在 `/bastion` 下不再清 `cp_token`；新增 `bastion-check-paths.py` 静态门禁与 `bastion-asset-access-button.js` 按钮路径浏览器回归；Agent 接入页展示的 API base/spec 地址改指 `/api/bastion` 通道，三处 Swagger 链接不再落到主站（静态 Swagger UI 本身仍属 E003 外部依赖缺口）。修复后 popup 直达 `/bastion/access?asset=...`，会话 201、WS 帧、`hostname` / `whoami` 远端回显。注：修复前证据 `asset-access-before.json` 由首版脚本生成，其中 `cpTokenPreserved` 一项口径后来修正（该路径以子应用 Cookie 会话登录、本就未持有 `cp_token`，该项不构成实证），判据以 `popupUrl` / `bareAccessDocs` / `sessionCreated` / `terminalOpened` 为准 |

修复后线上全量复测：`checks 14/14`、`resource-group-parity 52/52`、`shape-table-parity 49/49`、`endpoints_bad 0`、`verdict PASS`（`parity-report.json`）；`corpus-parity.json` 22 条 0 形状不匹配；`menu-page-parity.json` 73/73；`browser-parity.json` / `ssh-e2e.json` / `access-ssh.json` / `asset-access-button.json` 四个浏览器门禁均 `ok=true`；`bastion-check-paths.py` PASS（0 处缺前缀）；nginx 兜底实测 `HTTP 301 location: /bastion/access?asset=x` 且 `/login`、`/api/auth/mode`、`/health/live` 未受影响；`reference_lock.py check` 未漂移；`go test ./...` 全绿。

## 7. 未闭合风险

| 风险 | 影响 | 处置 |
|---|---|---|
| E002 已收口（SSH/Telnet 面） | 图形面另见 E005 | 真实网关已上线；`ssh.InsecureIgnoreHostKey()` 仅适用于内网受控目标，公网资产接入前须改 known_hosts 校验 |
| E005 图形协议网关与录像/远程文件系统未接入 | RDP/VNC/Guacamole、录像回放、SFTP 不可用 | 相关 WebSocket 仍 501 + 10017，不伪装成功；待 guacd/存储接入 |
| 资产凭据以明文存 `bastion.asset` | SSH 网关需要真实密码/私钥；HTTP 响应已脱敏 | 生产应加密静态存储并加 MFA 解密流程（参照前端已有 `decrypt` 接缝） |
| E003 外部身份/通知依赖未接入 | OIDC / WebAuthn / LDAP / 短信 / 邮件 / 企微 / AI / Agent 网关流程不可用 | 返回契约形状，不写假成功；凭据到位后按端点表逐个替换 |
| C004 闭源后端行为推断 | 动作类端点的服务端副作用与状态机仍无法逐条比对 | **静态端点形状已由 C014 的 22 条语料锁定**；动作端点按端点表分批录制，保持已接受边界 |
| 参照实例（18088）为运行时依赖 | 实例若停止，增量语料录制不可复现 | 原始 DDL、结构化清单、22 条语料与 7 个模板均已落盘归档，构建与回归不依赖实例在线 |
| 子应用 `/login` 的 admin/admin 弱口令 | 直接暴露子应用登录入口时存在弱凭据 | 生产建议强制走工作台 SSO Bearer（已支持）；后续关闭密码登录或改强凭据 |
| 动作端点探测会写入少量 `probe` 组实体 | 生产 `bastion_entities` 残留测试数据 | CRUD 用例结束即 DELETE；全量探测写入的实体可由运维按 `group_name='probe'` 清理 |

## 8. 结论

**PASS（带明确缺口，第三轮已升级）**。前端 511/511 源码级集成、256 条端点契约全部可达、14 项线上断言 / 52 条资源组分页 / 49 条响应形状差分全绿；第三轮新增 **Go 测试 21/21、逐页浏览器 73/73、参照/实现形状差分 22 条 0 不匹配、真实 UI 新建资产成功、真实 SSH 网关端到端登录 10.26.8.51 成功**；底座 204 端点零回归、goose v20（68 表 / 237 索引）。

按老板要求隔离部署**同版本官方 v3.10.3 实例**取得真实 DB schema 与 22 条参照语料（C013/C014/C015/C016）；第三轮进一步以该 schema 的**列级默认值**校正自研后端读写两侧，修掉「创建资产白屏」（C017），并把逐页自测暴露的静态端点/资产树/CSP 缺陷逐条对齐官方语料（C018）。差异台账 24 → **28 条**（16 已解决 / 10 已接受 / 2 真实缺口）。

**E002 的 SSH/Telnet 面已由真实网关收口**：官方 ExportSession 契约 + RFC6455/WebSocket + `x/crypto/ssh` PTY，浏览器 WS 实跑 `hostname` 回报 `nv-m2-k8s-0ae0-10.26.8.51`、`whoami` 回报 `root`；`/bastion/access` 资产树双击 → 会话 → 终端提示符的完整用户路径同样通过，会话审计落 `bastion.session`。剩余缺口重划为 **E005 图形协议网关/录像/远程文件系统**与 **E003 外部身份与通知依赖**，仍按技能要求登记为真实 gap，不计入已完成，也不伪装通过；C004 动作端点服务端状态机保持已接受边界。逐页自测剩余的 7 个 404 均为占位 ID / 空 sessionId 的预期业务码 10000（C019），浏览器控制台登录前 `/account/info` 的 401 属未登录态正常探测。
