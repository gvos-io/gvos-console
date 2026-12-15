# gvos-console 功能规格说明书（Functional Spec）

| 字段 | 值 |
|---|---|
| 隶属 | [PRD.md](PRD.md) |
| 版本 | v1.0 |
| 状态 | 已定稿 |
| 日期 | 2026-11-22 |

**用法**：开发与验收以本文件 **FR-ID** 为准。实现某个功能时，在 PR/提交说明中引用 FR-ID。  
**优先级**：P0 = MVP 必做；P1 = 第二期；P2 = 后续。

---

## 0. 约定

### 0.1 状态与权限码

权限码用于 RBAC（console 自有）。未授予则：菜单不可见 + BFF 返回 403。

| 权限码 | 含义 |
|---|---|
| `ops.dashboard.read` | 工作台 |
| `ops.accounts.read` / `ops.accounts.write` | 账户查看/创建 |
| `ops.accounts.topup` | 充值调账 |
| `ops.rates.read` / `ops.rates.write` | 费率 |
| `ops.gateways.read` / `ops.gateways.write` | 网关 |
| `ops.cdr.read` | 话单 |
| `ops.recording.read` / `ops.recording.write` | 录音查看/全局开关 |
| `ops.risk.read` / `ops.risk.write` | 风控 |
| `ops.blocklist.read` / `ops.blocklist.write` | 黑名单 |
| `ops.ipallow.read` / `ops.ipallow.write` | IP 准入 |
| `ops.packages.read` / `ops.packages.write` | 套餐 |
| `ops.registrations.read` | 注册 |
| `ops.reports.read` / `ops.reports.write` | 报表 |
| `ops.webhooks.read` / `ops.webhooks.write` | Webhook |
| `ops.axb.read` / `ops.axb.write` | AXB |
| `ops.teardown.write` | 强制拆线 |
| `ops.keys.write` | core API Key |
| `ops.system.read` | 系统信息 |
| `ops.audit.read` | 审计 |
| `ops.users.admin` | 操作员与角色管理 |

租户门户不使用权限码：门户面按租户身份（tenant_id）门禁（见 FR-PORTAL-*；2026-12 清理移除了 `portal.*` 与 `ops.system.write` 死码）。

### 0.2 预置角色（MVP）

| 角色 | 权限摘要 |
|---|---|
| `super_admin` | 全部 |
| `finance` | dashboard、accounts、topup、packages、cdr、reports、audit.read |
| `ops_network` | dashboard、gateways、ipallow、registrations、teardown、cdr.read、recording.read |
| `risk` | dashboard、risk、blocklist、cdr.read、audit.read |
| `auditor` | 所有 `*.read` + audit.read，无写 |
| `tenant_admin` | 仅 portal 权限 |

### 0.3 core API 前缀

除非注明，运营台经 BFF 调用：

`{GVOS_CORE_BASE_URL}/v1/admin/...`

错误包络：`{"error":{"code","message"}}`（透传或映射后返回前端）。

分页：`cursor` + `limit`（默认 50，上限 500）→ 响应 `next_cursor`。

---

## 1. 平台基础（Platform）

### FR-PLAT-001 工程脚手架 — P0

**描述**：创建可构建的前后端工程。  
**要求**：

- 目录建议：
  ```
  gvos-console/
    api/          # Go BFF：cmd/, internal/{auth,rbac,audit,bff,store}/, configs/
    web/          # Arco Design Pro Vue
    docs/
    deploy/
    AGENTS.md
    README.md
  ```
- 后端：**不**引入微服务框架；用 Go 1.22+ `net/http`（推荐）或 Gin 单进程即可。
- `api` 提供 `GET /healthz`；配置：`GVOS_CORE_BASE_URL`、`GVOS_CORE_API_KEY`、`CONSOLE_DB_DSN`、`JWT_SECRET`。
- `web` 开发代理指向 `api`；生产由 nginx/gateway 反代。
- 品牌文案：gvos（禁止 G-VOS）。

**验收**：本地 `docker compose` 或脚本可启动 api+web；打开登录页。

---

### FR-PLAT-002 BFF 核心代理 — P0

**描述**：统一 HTTP 客户端访问 gvos-core。  
**要求**：

- Typed client（推荐由 core OpenAPI 生成或手写稳定封装）。
- 注入 `Authorization: Bearer <server key>`；注入/传递 `X-Request-Id`。
- 动钱类自动带 `Idempotency-Key`（见 FR-ACCT-003）。
- 超时可配（默认 10s）；core 不可达返回 `503` + `CORE_UNAVAILABLE`。
- **不**把 core key 写入任何前端响应。

**验收**：单测 mock core；集成测打 `/v1/stats` 成功。

---

### FR-PLAT-003 认证（登录/登出/刷新）— P0

**描述**：操作员本地账号登录。  
**要求**：

- 注册表：`console_users`（id, username, password_hash, display_name, role_ids, tenant_id nullable, status, created_at）。
- `POST /api/v1/auth/login` → JWT（含 sub, roles, perms, tenant_id）。
- `POST /api/v1/auth/logout`；`GET /api/v1/auth/me`。
- 密码 argon2id；失败次数可后续做锁定（P1）。
- 首装种子：`admin` / 随机初始密码（打印到日志一次）或 env `CONSOLE_BOOTSTRAP_PASSWORD`。

**验收**：错误密码 401；正确登录后可访问需鉴权接口。

---

### FR-PLAT-004 RBAC 与路由守卫 — P0

**描述**：角色-权限-菜单。  
**要求**：

- 后端每个写/读接口声明所需 permission。
- 前端：Arco Pro 权限路由；无权限隐藏菜单；直链无权限页 → 403 页。
- 角色可配置（超管 UI，见 FR-SYS-002）；MVP 可用迁移种子写死五角色。

**验收**：`finance` 角色看不到网关写入口；强制请求 BFF 网关写接口返回 403。

---

### FR-PLAT-005 操作审计 — P0

**描述**：记录 console 侧写操作。  
**要求**：

- 表 `console_audit_logs`：actor_user_id, action, resource_type, resource_id, payload_digest, request_id, ip, result, created_at。
- 覆盖：登录成功/失败、充值、账户创建、费率/网关/风控/黑名单/IP/套餐/录音开关/API Key/用户角色变更。
- 查询 API：`GET /api/v1/audit?cursor&limit&actor&action`（需 `ops.audit.read`）。
- UI：系统 → 操作审计。

**验收**：完成一次充值后审计中有对应记录且含操作者。

---

### FR-PLAT-006 统一错误与国际化文案 — P0

**要求**：

- 前端错误组件展示 `code` + `message`。
- 对已知 code（`INSUFFICIENT_CREDIT`、`FORBIDDEN`、`RATE_LIMITED` 等）可映射中文提示。
- UI 默认中文；关键名词保留 gvos / CDR / LCR 等业界词。

**验收**：故意触发 401/403 有明确提示，非空白闪烁。

---

## 2. 工作台（Dashboard）

### FR-DASH-001 运营工作台 — P0

**权限**：`ops.dashboard.read`  
**数据**：`GET /v1/stats`；可选 `GET /healthz`。  
**UI**：

- 卡片：live calls、今日消费/通数（以 stats 实际字段为准）、组件健康。
- 异常提示：core 不可达、健康失败。
- 不在此页做配置修改。

**验收**：core 正常时卡片有数；停 core 后显示不可用态而非白屏。

---

### FR-DASH-002 租户概览 — P1（门户）

**权限**：租户登录（门户面按 tenant_id 门禁，不设权限码）  
**数据**：`GET /v1/tenant/stats`、`GET /v1/tenant/me`。  
**验收**：仅本租户数据。

---

## 3. 账户与充值（Accounts）

### FR-ACCT-001 账户列表 — P0

**权限**：`ops.accounts.read`  
**数据**：`GET /v1/admin/accounts`  
**UI**：ProTable；列至少含账户 ID、租户、余额/信用相关字段（以 API 为准）、状态。  
**验收**：列表可刷新；空态友好。

---

### FR-ACCT-002 创建账户 — P0

**权限**：`ops.accounts.write`  
**数据**：`POST /v1/admin/accounts`  
**UI**：抽屉/弹窗表单；提交成功刷新列表；失败展示 error.code。  
**验收**：创建成功后列表可见；审计有记录。

---

### FR-ACCT-003 充值 / 调账 — P0

**权限**：`ops.accounts.topup`  
**数据**：`POST /v1/admin/accounts/{id}/topup`  
**要求**：

- 二次确认弹窗（账户、金额、方向）。
- BFF 生成 `Idempotency-Key`；用户重复提交同一表单会话复用同一 key。
- 禁止前端直连。

**验收**：双击确认只成功一笔；审计完整。

---

### FR-ACCT-004 账户详情 — P1

余额变动摘要、套餐用量入口、最近 CDR 入口。  
依赖列表/用量/CDR API 组合。

---

## 4. 费率与套餐（Rates / Packages）

### FR-RATE-001 费率列表 — P0

**权限**：`ops.rates.read`  
**数据**：`GET /v1/admin/rates`  
**验收**：表格展示前缀/价格/步长等返回字段。

---

### FR-RATE-002 费率 Upsert — P0

**权限**：`ops.rates.write`  
**数据**：`PUT /v1/admin/rates`  
**要求**：表单校验；成功提示；审计。  
**验收**：写入后再 GET 可见。

---

### FR-PKG-001 套餐列表与定义 — P0

**权限**：read/write 对应 `ops.packages.*`  
**数据**：`GET/PUT /v1/admin/packages`  
**验收**：可查看并更新定义。

---

### FR-PKG-002 套餐用量查询 — P0

**权限**：`ops.packages.read`  
**数据**：`GET /v1/admin/packages/usage`（按 API 查询参数）  
**UI**：按账户查询用量。  
**验收**：合法账户返回用量；非法参数 400 提示。

---

## 5. 网关与路由（Gateways）

### FR-GW-001 网关列表 — P0

**权限**：`ops.gateways.read`  
**数据**：`GET /v1/admin/gateways`  
**UI**：展示优先级/LCR 成本相关字段、状态。

---

### FR-GW-002 网关更新 — P0

**权限**：`ops.gateways.write`  
**数据**：`PUT /v1/admin/gateways`（**整组替换语义**时必须）：

- UI 明确警告「将替换整套网关配置」。
- 提交前 diff 或摘要确认。

**删除**：`DELETE /v1/admin/gateways/{id}` 单独支持（若与整组替换并存，以 core 行为为准）。  
**验收**：误操作路径有确认；成功后列表一致；审计。

---

## 6. 话单与录音（CDR / Recording）

### FR-CDR-001 CDR 查询 — P0

**权限**：`ops.cdr.read`  
**数据**：`GET /v1/admin/cdrs?cursor=&limit=`  
**UI**：

- 筛选：以 API 支持的 query 为准（call_id、账户、时间等；不支持的先不做假筛选）。
- 表格 +「加载更多/下一页」基于 `next_cursor`。
- 行操作：查看录音（若有）。

**验收**：翻页稳定；无重复丢页。

---

### FR-CDR-002 CDR 导出 CSV — P0（小数据）/ P1（大数据异步）

**P0**：当前页或累计已加载行导出 CSV（纯前端）。  
**P1**：`FR-TASK-001` 异步导出全量。

---

### FR-REC-001 全局录音开关 — P0

**权限**：`ops.recording.write`（读用 read）  
**数据**：`GET/POST /v1/admin/recording`  
**UI**：开关 + 确认。  
**验收**：切换后 GET 状态一致。

---

### FR-REC-002 通话录音回放 — P0

**权限**：`ops.recording.read`  
**数据**：`GET /v1/recording/{call_id}`、`GET /v1/recording/{call_id}/{track}`  
**要求**：经 BFF 流式代理或签名短时 URL（**不可**把 internal 凭证暴露给浏览器长期持有）。  
**验收**：有录音的通话可列出轨并播放/下载。

---

## 7. 风控与准入（Risk / Policy）

### FR-RISK-001 风控规则查看 — P0

**权限**：`ops.risk.read`  
**数据**：`GET /v1/admin/risk-rules`

---

### FR-RISK-002 风控规则替换 — P0

**权限**：`ops.risk.write`  
**数据**：`PUT /v1/admin/risk-rules`  
**要求**：整组替换警告 + 确认；审计含摘要。  
**验收**：替换后 GET 一致。

---

### FR-BL-001 黑名单列表/新增/删除 — P0

**权限**：`ops.blocklist.read/write`  
**数据**：

- `GET/POST /v1/admin/blocklist-entries`
- `DELETE /v1/admin/blocklist-entries/{id}`（id 形如 `scope:pattern`）
- 可选：`GET /v1/admin/blocklist-sources`

**验收**：增删后列表正确。

---

### FR-IP-001 IP 准入规则 — P0

**权限**：`ops.ipallow.read/write`  
**数据**：

- `GET/POST /v1/admin/ipallow/rules`
- `DELETE /v1/admin/ipallow/rules/{id}`

**要求**：

- 清空白名单必须二次确认，并传递 core 要求的 `confirm_empty:true`。
- 最后一条删除若 409，UI 解释原因。

**验收**：空表确认流程可测；取消不改数据。

---

## 8. 注册与拆线（Signaling Ops）

### FR-REG-001 注册镜像 — P0

**权限**：`ops.registrations.read`  
**数据**：`GET /v1/admin/registrations`  
**UI**：只读表；支持简单过滤（前端）。

---

### FR-TEAR-001 强制拆线 — P1

**权限**：`ops.teardown.write`  
**依赖**：若 core 无 admin teardown HTTP，则：

1. 本 FR 状态标为 **Blocked**，在 `docs/gaps.md` 记录；
2. 或实现为「发布 `gvos.call.teardown`」仅当 console 被授权连 NATS **且**产品确认（默认不推荐浏览器侧）；优先推动 core 增加 `POST /v1/admin/calls/{call_id}/teardown`。

**验收**：有 API 后：输入 call_id → 成功触发 → 审计。

---

## 9. 报表 / Webhook / AXB / Keys

### FR-RPT-001 报表查看与 Rollup — P1

**权限**：`ops.reports.read/write`  
**数据**：`GET /v1/admin/reports`、`GET /v1/admin/reports/views`、`POST /v1/admin/reports/rollup`  
**UI**：表格 + 触发汇总按钮（写权限）。

---

### FR-WH-001 Webhook 管理（运营）— P1

**权限**：`ops.webhooks.*`  
**数据**：`GET/POST/DELETE /v1/admin/webhooks`  
**验收**：可注册与删除；密钥展示遵循「仅创建时一次」若 API 如此。

---

### FR-AXB-001 AXB 绑定 — P1

**权限**：`ops.axb.*`  
**数据**：`POST/GET/DELETE /v1/admin/axb/bindings`、`GET /v1/admin/axb/stats`

---

### FR-KEY-001 core API Key 管理 — P0

**权限**：`ops.keys.write`（列表可读可并入 system.read）  
**数据**：`POST/GET /v1/admin/keys`、`DELETE /v1/admin/keys/{prefix}`  
**要求**：明文 key **仅创建响应展示一次**；UI 强调复制；列表只显示前缀。  
**验收**：创建→复制→吊销流程完整。

---

## 10. 系统（Console 域）

### FR-SYS-001 系统信息 — P0

展示：console 版本、对接的 `GVOS_CORE_BASE_URL`（可打码）、core health。  
无敏感密钥。

---

### FR-SYS-002 操作员与角色管理 — P0

**权限**：`ops.users.admin`  
**要求**：CRUD 用户；启停；分配预置角色；重置密码（临时密码一次展示）。  
**验收**：新建 `finance` 用户登录后权限符合 §0.2。

---

### FR-SYS-003 录音与其它全局设置入口 — P0

聚合 FR-REC-001 等到「系统设置」页，避免入口分散（菜单可双链）。

---

## 11. 租户门户（Portal）

### FR-PORTAL-001 门户登录与隔离 — P1

- 用户 `tenant_id` 非空 → 只能进 `/portal`。
- BFF 调用 `/v1/tenant/*`，禁止改用 admin 接口拼他租户 ID。

**验收**：越权访问 `/api/v1/ops/...` 或篡改 tenant → 403。

---

### FR-PORTAL-002 门户页面集 — P1

| 页 | core |
|---|---|
| 我的信息 | `GET /v1/tenant/me` |
| 子账户 | `GET /v1/tenant/accounts` |
| 话单 | `GET /v1/tenant/cdrs` |
| 统计 | `GET /v1/tenant/stats` |
| 套餐用量 | `GET /v1/tenant/packages/usage` |
| Webhook | `GET/POST /v1/tenant/webhooks` |
| 可选直播 | `GET /v1/tenant/cdr-stream`（WS 经 BFF 代理，P2） |

---

## 12. 任务与导入导出（Tasks）

### FR-TASK-001 异步导出任务 — P1

- console DB 存任务；worker 分页拉 core CDR 写对象存储或本地文件。
- UI：任务列表、下载、失败重试。

### FR-TASK-002 CSV 批量导入费率/账户 — P1

- 校验 → 预览 → 确认 → 逐条调 core API（带幂等）。
- 失败行报告下载。

---

## 13. 实时与可观测（Realtime）— P2

### FR-RT-001 NATS 只读订阅看板

console-api 订阅 `gvos.risk.alert` 等，推送到前端（SSE/WS）。  
**禁止** console 发布计费相关命令（除经产品批准的 teardown 通道）。

### FR-RT-002 告警列表

对接 Alertmanager Webhook 入 console DB（可选）。

---

## 14. core API 映射总表（运营台 P0/P1）

| FR | Method | core Path |
|---|---|---|
| FR-DASH-001 | GET | `/v1/stats` |
| FR-ACCT-001 | GET | `/v1/admin/accounts` |
| FR-ACCT-002 | POST | `/v1/admin/accounts` |
| FR-ACCT-003 | POST | `/v1/admin/accounts/{id}/topup` |
| FR-RATE-001 | GET | `/v1/admin/rates` |
| FR-RATE-002 | PUT | `/v1/admin/rates` |
| FR-PKG-001 | GET/PUT | `/v1/admin/packages` |
| FR-PKG-002 | GET | `/v1/admin/packages/usage` |
| FR-GW-001 | GET | `/v1/admin/gateways` |
| FR-GW-002 | PUT/DELETE | `/v1/admin/gateways` / `.../{id}` |
| FR-CDR-001 | GET | `/v1/admin/cdrs` |
| FR-REC-001 | GET/POST | `/v1/admin/recording` |
| FR-REC-002 | GET | `/v1/recording/{call_id}`、`.../{track}` |
| FR-RISK-001/002 | GET/PUT | `/v1/admin/risk-rules` |
| FR-BL-001 | GET/POST/DELETE | `/v1/admin/blocklist-entries` |
| FR-IP-001 | GET/POST/DELETE | `/v1/admin/ipallow/rules` |
| FR-REG-001 | GET | `/v1/admin/registrations` |
| FR-RPT-001 | GET/POST | `/v1/admin/reports*` |
| FR-WH-001 | GET/POST/DELETE | `/v1/admin/webhooks` |
| FR-AXB-001 | * | `/v1/admin/axb/*` |
| FR-KEY-001 | * | `/v1/admin/keys` |
| FR-PORTAL-002 | * | `/v1/tenant/*` |

**禁止映射到 UI**：`/v1/call/*`、`/v1/internal/*`。

---

## 15. BFF 自身 API 一览（console-api）

前缀建议：`/api/v1`。

| Method | Path | 说明 |
|---|---|---|
| POST | `/auth/login` | 登录 |
| POST | `/auth/logout` | 登出 |
| GET | `/auth/me` | 当前用户 |
| GET | `/audit` | 审计列表 |
| CRUD | `/users`、`/roles` | 用户角色（超管） |
| * | `/ops/**` | 对 core admin 的安全代理（可按资源拆路由） |
| * | `/portal/**` | 对 core tenant 的安全代理 |
| GET | `/healthz` | 存活 |
| GET | `/readyz` | 就绪（含 DB；可选探测 core） |

具体路由命名实现可调整，但 **权限与审计语义不可弱化**。

---

## 16. UI/UX 规范（Arco Design Pro）

1. 使用 Pro 的布局、多页签（可选）、权限路由方案，避免自造轮子。
2. 列表优先 `Table` + 服务端翻页（cursor）；不要一次拉全表除非 API 无分页且数据量确认很小。
3. 危险操作（整组替换、清空 IP、充值、吊销 Key）使用 `Modal.confirm`，文案含后果。
4. 金额展示：按 core 返回精度展示；输入限制小数位与 core 语义一致（7 位小数进一由 **core** 执行，UI 不做第二次进位逻辑）。
5. 空态、加载态、错误态三态齐全。
6. 主题：跟随 Arco；品牌名显示 **gvos**；避免通用 AI 紫白模板感，以 Pro 默认为基线做有限度定制即可。

---

## 17. 测试要求

| 类型 | 要求 |
|---|---|
| 单元 | BFF 权限中间件、幂等 key、错误映射 |
| 契约 | mock core 的关键路径（accounts/topup/cdrs/stats） |
| E2E（P1） | 登录 → 充值 → CDR 查询 关键路径 |
| 安全 | 租户越权、key 不泄露、CSRF（若 cookie） |

---

## 18. 缺口登记（实现时维护）

创建 `docs/gaps.md`，模板：

| 缺口 | 阻塞 FR | 建议 core 变更 | 状态 |
|---|---|---|---|
| 例：无 admin teardown HTTP | FR-TEAR-001 | `POST /v1/admin/calls/{id}/teardown` | open |

---

## 19. FR 优先级索引

### P0

FR-PLAT-001 ~ 006，FR-DASH-001，FR-ACCT-001 ~ 003，FR-RATE-001 ~ 002，FR-PKG-001 ~ 002，FR-GW-001 ~ 002，FR-CDR-001 ~ 002(P0 部分)，FR-REC-001 ~ 002，FR-RISK-001 ~ 002，FR-BL-001，FR-IP-001，FR-REG-001，FR-KEY-001，FR-SYS-001 ~ 003。

### P1

FR-DASH-002，FR-ACCT-004，FR-RPT-001，FR-WH-001，FR-AXB-001，FR-TEAR-001，FR-PORTAL-001 ~ 002，FR-TASK-001 ~ 002，CDR 异步导出。

### P2

FR-RT-001 ~ 002，cdr-stream 代理，OIDC，白标。

---

## 20. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 与 PRD v1.0 同步定稿 |
| v1.1 | 2026-11-22 | 与 PRD v1.1 对齐：后端轻量 BFF，无微服务框架 |
