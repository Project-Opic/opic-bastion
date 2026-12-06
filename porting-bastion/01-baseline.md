# 行为基线账（第一本账）

把「参照实现的行为」变成可执行证据。四类证据逐条列明，**并如实标注无法建立的部分**。

## 1. 测试移植

| 上游测试 | 守护的行为 | 本实现对应 | 状态 |
|---|---|---|---|
| `tests/http-response.test.mjs` | 204 返回 undefined、JSON null 保留、文本响应、非法 JSON 抛错、400+10010 的错误对象与访问拒绝跳转 | `contract.go` 的 `noContent` / `fail` / `ok` + `bastion_test.go::TestLoginContract` | 行为级改写（Go 侧无法复现浏览器 `window.location`，跳转差异由 T001/C002 覆盖） |
| `tests/login-request.test.mjs` | 未选认证来源默认 password、LDAP 需显式启用、密码原样保留 | 参照前端源码原样保留于 `frontend/bastion/tests/`，构建内可跑 | 源码级保留 |
| `tests/api-error-i18n.test.mjs` | `errors.<code>` 文案翻译与未知码回退 | `errcodes_gen.go`（56 条 zh-CN 文案）+ `TestErrorCodesFromReference` | 已对齐 |
| `tests/nt_api_test.py` | `X-Auth-Token` 鉴权、204、契约发现 `/swagger/doc.json` | `handleSwagger` 暴露 245 条路径形状；鉴权改双模式（C002） | 部分对齐（鉴权头差异已登记） |
| 其余 5 个 `.test.mjs`（access-request / ai / ldap / license / ai-socket） | 前端纯函数与展示逻辑 | 源码原样复制，未改写 | 保留 |

统计：上游 **9** 个测试文件，本实现新增 **9** 个 Go 行为测试（`internal/api/bastion/bastion_test.go`），上游测试 **9/9 随源码保留**；无法直接移植的浏览器运行时断言 **1 类**（`window.location` 跳转），已在 C002/T001 登记。

### 响应形状基线（2026-12-06 补建）

参照后端闭源，无法录制动态响应，但前端 `src/api/*.ts` 的 TypeScript 返回类型标注（`as Foo[]` / `as Foo` / `as Foo | null`）是**可回查的形状契约**。此前后端靠关键词启发式猜形状，导致线上首屏白屏（C007）。现由 `scripts/bastion-gen-shapes.py` 生成：

| 证据 | 数量 | 用途 |
|---|---|---|
| 模板形状 `responseShapes` | 137 | `stub` 按 `EndpointSpec.Path` 查表返回 |
| 精确形状 `exactResponseShapes` | 79 | 静态路径形状差分 |
| 路径接管 `declaredShapes` | 49 | 补齐契约生成器把 `${this.group}` 当单段变量所漏掉的多段真实路径（如 `/admin/assets/tags`） |
| 人工覆盖 `OVERRIDES` | 4 | 每条附前端源码行号证据；无调用点的 `/overview/*` 4 条猜测已删除，不猜形状 |

明细与逐条来源见 `porting-bastion/response-shapes.json` 的 `evidence` 数组。线上守护：`first-screen-shapes`（11 条）、`shape-table-parity`（49 条）、Go `TestFirstScreenResponseShapes` / `TestShapeTableCoversDashboard`。

## 2. 差分语料

**覆盖缺口已补齐（2026-12-06，见 C014）**：同版本官方 v3.10.3 实例已在 192.168.3.200:18088 隔离部署并完成 `/setup` 初始化，参照侧不再是"不可录制"。录制的是**形状级**语料（状态码、顶层类型、对象键集合、数组元素键集合），值与数据量差异单独归类，不把空库/产品文案当作规格。

| 语料 / 证据 | 守护的行为 | 结果 |
|---|---|---|
| `corpus-bastion/reference-v3.10.3/*.json`（22 个端点） | 参照侧真实响应（品牌、许可证、菜单树、监控、分页、账号信息、版本、初始化状态等） | 官方实例录制，含 `*.status` |
| `corpus-bastion/impl-v3.10.3/*.json`（同批 22 个端点） | 生产 `/api/bastion` 同路径响应 | 部署后重录，两侧同名一一对应 |
| `scripts/bastion-corpus-verify.py` | 形状级差分；空数组不误判为形状缺陷 | 输出 `porting-bastion/corpus-parity.json` |
| `porting-bastion/corpus-parity.json` | 22 条差分判定 | **shape_mismatch 0** / match 7 / data_only 12 / implementation_superset 3 |
| `porting-bastion/reference-shapes.json` | 7 个参照形状模板的来源与零值化标记 | `corpus_shapes_gen.go` 的生成依据 |
| `corpus-bastion/login-contract.input.json` | 登录请求体形状 | 输入已固化；期望输出由 `TestLoginContract` 断言 |
| `porting-bastion/parity-report.json` | **实现侧** 247 条端点的响应状态与形状 | 角色仍为实现侧回归基线，不与参照侧语料混用 |

仍不做的两件事：① 不反编译闭源二进制；② 不伪造动作类端点的成功写操作或真实运行时指标（模板递归零值化，C016 登记值级差异）。

## 3. 线路形状测试

| 协议 / 接口 | 锁定的内容 | 测试位置 |
|---|---|---|
| `POST /api/bastion/login` | 200 + `{token, needTotp:false}` + `Set-Cookie`；错凭据 400 + `{code:10004, message:"账号或密码不正确"}` | `TestLoginContract`；parity `login-contract` / `error-envelope` |
| `GET /api/bastion/<group>` | 裸数组 | `TestResourceCRUDParity` |
| `GET /api/bastion/<group>/paging` | `{items:[], total:n}`，`page`/`size`/`page_size` 兼容 | `TestResourceCRUDParity`；parity `resource-crud-parity` |
| `PUT/DELETE /api/bastion/<group>/<id>` | 204 无响应体 | `TestResourceCRUDParity` |
| `GET /api/bastion/<group>/<id>` 不存在 | 404 + `{code:10000}` | `TestResourceCRUDParity` |
| 契约外请求 | 404 + `{code:40400}`（与业务 10000 可区分） | `TestEndpointCoverage` |
| 失败响应包络 | 所有非 2xx 均为 `{message:string, code:number}` | `fail()` + `TestErrorCodesFromReference` |
| 56 条业务错误码 | 中文文案逐字取自 `locales/zh-CN.json` | `errcodes_gen.go`；`TestErrorCodesFromReference` |
| 245 条路径形状 | 每条参照端点都能被分发命中（无 40400） | `TestEndpointCoverage`；parity `endpoint-coverage` |
| 关键静态端点 | `/account/info`（menus/permissions）、`/admin/menus`、`/branding`、`/license`、`/login-status`、`/properties`、`/swagger/doc.json` | `TestSpecialEndpointsParity`；parity `static:*` |
| 底座 A 层 | 204 个既有 `/api` 端点与 `returnInfo` 包络不变 | `go build ./...` + 生产 `/health/live` |

## 4. 示例与文档入编译

| 示例 | 是否在构建内 | 覆盖的接缝 |
|---|---|---|
| `frontend/bastion/`（511 个源文件） | 是，`frontend/Dockerfile` 的 `bastion-builder` 阶段 | 整个参照前端参与生产构建，公共 API 一改立刻报错 |
| `internal/api/bastion/routes_gen.go` | 是，`go build ./...` | 端点契约表进编译，端点漂移导致覆盖率测试失败 |
| `internal/api/bastion/errcodes_gen.go` | 是 | 错误码文案进编译，i18n 键缺失可被测试发现 |
| `scripts/bastion-apply-seams.py` | 否（构建期工具） | 可重复执行，上游同步后重放 9 处接缝改写 |

## 覆盖缺口

| 未覆盖部分 | 原因 | 风险 | 计划 |
|---|---|---|---|
| 动作类端点的服务端状态机与副作用顺序 | 已取得同版本后端，但逐端点构造输入会改变参照实例状态 | 连接测试、审批、会话断开等时序行为仍未逐条比对 | C004 保留为已接受边界；按端点表分批录制 |
| WebSocket 协议帧序列 | 无 guacd / 协议网关 | 终端与回放功能不可用 | E002（真实缺口） |
| 外部身份与通知服务的响应 | 凭据不可得 | OIDC/WebAuthn/LDAP 等流程不可用 | E003（真实缺口） |
| 逐字段领域校验 | 规则在闭源后端 | 表单可能接受参照后端会拒绝的输入 | 按前端表单校验规则分模块补齐 |

### 资源组基线（2026-12-06 第二次补建）

参照前端 `src/api/core/api.ts` 的 `Api<T>` 基类 6 个标准方法路径全部由子类的 `super(group)` 实参决定，而 **52 条声明里 48 条是多段**（`admin/sessions`、`admin/assets`、`admin/notifications/channels` 等）。后端若按斜杠段数猜 group，所有基类 CRUD/分页都会落空。现由 `scripts/bastion-gen-groups.py` 生成：

| 证据 | 数量 | 用途 |
|---|---|---|
| `resourceGroups`（`groups_gen.go`） | 52 | `handleResource` 整串匹配集合路径与单体路径，任意段数 |
| 多段 group | 48 | 逐组线上验证 `GET /{group}/paging` 返回 `PageData{items,total}` |
| 精确声明清单 | `api-resource-groups.json` | `bastion-parity.py::resource-group-parity` 的判据来源 |

浏览器级证据：`porting-bastion/browser-parity.json` 记录**修复后**真实登录的 network 与 console（`verdict.ok=true`）；修复前的 `[]` 响应与 `TypeError` 堆栈见 `03-acceptance.md` P-05 与 `02-differences.md` C010。

### 真实 DB schema 基线（2026-12-06 第三次补建，C013）

官方 v3.10.3 实例（PG18）`pg_dump --schema-only` 导出的 DDL 是**表结构的第一手证据**，取代此前「参照后端是多表模型」的推测。资产与生成链：

| 资产 | 数量 / 内容 | 用途 |
|---|---|---|
| `reference-deploy/schema/schema-v3.10.3.sql` | 3104 行 / 71 KB | 官方原始 DDL，可回查 |
| `porting-bastion/schema-inventory.json` | 68 表 / 788 列 / 237 索引 / 169 约束 | 结构化清单（列类型、可空、默认值、主键、索引定义） |
| 列类型分布 | text 488 / bigint 169 / jsonb 71 / boolean 46 / varchar 10 / numeric 4 | **无 timestamp、无外键、无唯一约束**；主键全为 `text`（少数为 `key`），时间用 `bigint` 毫秒 —— 与本移植既有判断一致 |
| `migrations/000020_bastion_real_schema.sql` | 独立 `bastion` schema，68 表 + 237 索引 | PG16 临时库 `bastion_ddl_test` 试跑通过后才上生产 |
| `internal/api/bastion/tables_gen.go` | 39/52 资源组 → 真实表路由 | 未命中的 13 组（配置/动作类）继续 JSONB 兜底 |
| `internal/api/bastion/realstore.go` | camelCase ↔ snake_case、NOT NULL 补零值、jsonb 转换、按 `created_at` 排序 | 真实表 CRUD，线上实证写入 `bastion.asset` |

线上实证：POST `/admin/assets` → `bastion.asset` 1 行（`created_at` 毫秒、`enabled=true` / `connection_mode='direct'` 由数据库默认值生效），`otechbase.bastion_entities` 同组 0 行；GET paging / getById 读回同一行；DELETE 204 后归零。

### 参照语料形状基线（2026-12-06，C014 / C015）

22 个端点两侧同批录制，`bastion-corpus-verify.py` 判定 **shape_mismatch 0**。此前靠启发式推断的 6 处形状缺陷（branding、/admin/license、/admin/menus、monitoring/overview、global-status、setup-status、/license）已按 `bastion-gen-corpus-shapes.py` 生成的 7 个模板精确接管；运行时指标递归零值化，只锁形状不伪装数据。保留的 12 条 `data_only` 与 3 条 `implementation_superset` 逐条登记为 C016，不强行对齐。


### 列级默认值基线（2026-12-06 第三轮，C017）

官方实例 `POST /admin/assets` 的**缺字段场景**给出了决定性证据：只传 `{name,ip}` 时返回 28 键完整对象，
`protocol:""`、`port:0`、`status:"active"`、`connectionMode:"direct"`、`enabled:true`、密码脱敏为 `"******"`；
`GET /admin/assets/paging` 的每行也带齐全部列。此前自研后端把 DB 的 NULL 列直接丢掉，导致
`AssetPage.tsx:387` 的 `record.protocol.toUpperCase()` 白屏。现由下表锁定：

| 基线资产 | 内容 | 用途 |
|---|---|---|
| `scripts/bastion-gen-entity-defaults.py` → `defaults_gen.go` | 39 组真实列零值（text→"" / bigint→0 / jsonb→[] 或 {} / boolean→DB 默认）+ 1 组产品语义默认 | create / get / paging / JSONB 兜底共用同一形状基准；INSERT 为所有列写值 |
| `normalize.go` | `normalizeEntity` 补齐+裁剪、`columnDefault` 语义优先、`sanitizeWire` 响应脱敏 | DB 内保留真实凭据，`ok/created` 统一脱敏；PUT/PATCH 过滤 `******` |
| 官方语料 | `corpus-bastion/reference-v3.10.3/asset_create.json`、`asset_create_missing.json` | 语义默认与「缺字段仍返回全列」的可观察证据 |
| 回归 | `normalize_test.go` 5 项 + `realstore_test.go` 的语义默认断言 | 任一组漏列 / NULL 回灌 / 默认值错写即失败 |

### 逐页与协议网关基线（2026-12-06 第三轮，C018 / E002）

| 基线资产 | 判据 | 结果 |
|---|---|---|
| `scripts/bastion-menu-test.js` → `menu-page-parity.json` | 从 `App.tsx` 提取的 73 条页面路由逐页真实登录访问，记录 pageerror / console error / ≥400 API | **73/73 PASS**；9 页有预期 404（占位 ID / 空 sessionId，C019） |
| `scripts/bastion-asset-repro.js` → `asset-repro.json` | 真实点击「新 建」→ 填表 → 保存 → 列表出现 → 无白屏 → 清理 | 6 项全绿（用户报的创建资产报错已复现并修复） |
| `scripts/bastion-ssh-e2e.js` → `ssh-e2e.json` | 官方前端消息协议 `1/2/6/9/0` 的真实 WebSocket 往返 | `hostname`=`nv-m2-k8s-0ae0-10.26.8.51`、`whoami`=`root`、`OPIC_SSH_E2E_OK` 回显 |
| `scripts/bastion-access-ssh.js` → `access-ssh.json` | `/bastion/access` 资产树双击 → `POST /portal/sessions` → 终端 → WS 帧含远端提示符 | `verdict.ok=true`，截图 `access-ssh.png` |
| `bastion.session` 审计行 | `status` / `connected_at` / `disconnected_at` | 断开后回写 `disconnected`，可查 |
