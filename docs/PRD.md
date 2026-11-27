# gvos-console 产品需求文档（PRD）

| 字段 | 值 |
|---|---|
| 产品名 | gvos-console |
| 版本 | v1.2（PRD） |
| 状态 | **已定稿，可供开发** |
| 日期 | 2026-11-22 |
| 关联仓库 | 本仓 `gvos-console`；上游控制面 [gvos-io/gvos-core](https://github.com/gvos-io/gvos-core) |
| 功能规格 | [functional-spec.md](functional-spec.md)（FR 编号为开发与验收唯一索引） |
| 技术方案 | [tech-design.md](tech-design.md) |
| 库表与缓存 | [data-model.md](data-model.md) |
| 核心数据结构 | [data-structures.md](data-structures.md) |
| 功能时序图 | [sequences.md](sequences.md) |
| 开发交接 | [../AGENTS.md](../AGENTS.md) |

---

## 1. 背景与问题

### 1.1 背景

gvos 是云原生话务运营平台：软交换编排、实时计费、NATS 事件总线、内置风控。控制面为 **gvos-core**（Go），信令/媒体边缘为 Kamailio + RTPengine。

core 已提供较完整的运营管理 HTTP 面（`/v1/admin/*`）与租户自助面（`/v1/tenant/*`），以及 OpenAPI（`GET /openapi.json`）。当前仅有内嵌 spike 管理页（`gvos-core` 内 `internal/api/ui.go`），无法支撑生产运营。

### 1.2 要解决的问题

1. 部署方（运营商 / 话批 / 虚商）缺少企业级**运营管理台**。
2. 下级租户/代理缺少**自助门户**（查余额、话单、用量）。
3. 管理能力散落在 curl / 运维手册，无法做 RBAC、审计、导出、批量任务。
4. 竞品（如昆石 VOS）以「账房 UI」为交付重心；gvos 需用 Web 控制台把 API-first 能力产品化。

### 1.3 产品一句话

**gvos-console 是 gvos 的管理与运营平台：运营员与租户通过 Web 使用 gvos-core 已暴露的 HTTP/MQ 能力，完成开户充值、费率路由、风控、话单报表与日常运维。**

---

## 2. 目标与成功标准

### 2.1 目标

| ID | 目标 | 度量 |
|---|---|---|
| G1 | 用正式控制台替代 spike `ui.go` | 生产部署不再依赖 `/` 内嵌页做日常操作 |
| G2 | 运营闭环可在 UI 完成 | P0 模块覆盖账户/费率/网关/风控/CDR/录音/工作台 |
| G3 | 权限与审计可交付政企/话批 | RBAC + 操作审计可查询；动钱操作有操作者身份 |
| G4 | 严格边界 | console **零**计费语义复刻；账不平只可能来自 core |
| G5 | 可被其他团队/智能体按规格实现 | 每个功能有 FR 编号、验收标准、core API 映射 |

### 2.2 非目标（本期不做）

- 在 console 内实现计费引擎、步长、锁定、对账算法。
- 浏览器直调信令面 `/v1/call/*` 或持有 `X-GVOS-Internal`。
- 直接 SSH/改写 Kamailio.cfg、RTPengine 运行时（除非未来独立「边缘配置」产品）。
- 完整 SSO/OIDC 联邦（可留扩展点；MVP 用本地账号 + 密码）。
- 重做 Prometheus/Grafana；监控页以嵌入或只读聚合为主。
- 移动端原生 App。

---

## 3. 用户与场景

### 3.1 角色（Persona）

| 角色 | 描述 | 典型诉求 |
|---|---|---|
| **超级管理员** | 部署方最高权限 | 全租户、系统设置、API Key、RBAC |
| **财务运营** | 管钱 | 开户、充值、套餐、对账报表、导出 |
| **网络/信令运维** | 管通 | 网关、IP 准入、注册、拆线、健康看板 |
| **风控专员** | 管风险 | 规则、黑名单、告警处置 |
| **只读审计** | 合规 | 只看 CDR/审计/报表，不能改配置 |
| **租户管理员** | 下级客户 | 本租户账户、话单、用量、自有 Webhook |

### 3.2 核心场景（User Stories 摘要）

1. 作为财务，我要给账户充值并留下操作记录，避免重复点击导致双充（幂等）。
2. 作为运维，我要在工作台一眼看到并发、今日消费、总线是否健康。
3. 作为风控，我要维护黑名单与 IP 白名单，清空白名单必须二次确认。
4. 作为租户，我只能看到本租户数据，不能看到其他租户。
5. 作为超管，我要按角色限制菜单：财务不能改网关，运维不能充值。

---

## 4. 产品形态

### 4.1 两个入口，一套代码

| 入口 | 路径建议 | 面向 | 调 core 平面 |
|---|---|---|---|
| **运营台** Ops Console | `/ops/*` | 部署方员工 | `/v1/admin/*` + `/v1/stats` |
| **租户台** Tenant Portal | `/portal/*` | 租户/代理 | `/v1/tenant/*` |

同一前端工程、同一 BFF；登录后按身份与角色进入不同布局/菜单。

### 4.2 信息架构（运营台一级菜单）

```
工作台
客户与账户
  ├ 账户树 / 列表
  ├ 充值与调账
  └ 套餐与用量
费率与路由
  ├ 费率表
  └ 网关 / LCR
话单与录音
  ├ CDR 查询
  └ 录音回放
风控与准入
  ├ 风控规则
  ├ 黑名单
  └ IP 准入
运营工具
  ├ 注册镜像
  ├ 强制拆线
  ├ AXB 隐私号
  ├ Webhook
  └ 报表
系统
  ├ API Key（core）
  ├ 录音全局开关
  ├ 操作员与角色（console）
  └ 操作审计（console）
```

租户台菜单更短：概览、子账户、话单、套餐用量、Webhook、个人设置。

---

## 5. 架构与边界（开发硬约束）

### 5.1 系统关系

```
[浏览器]
    │ HTTPS
[gvos-console-web]  Vue3 + Arco Design Pro
    │ HTTPS (JWT/Session)
[gvos-console-api]  Go BFF（net/http 或 Gin；console 域）
    │                        │
    │ Bearer API Key         │ 可选：NATS 只读订阅
    ▼                        ▼
[gvos-core HTTP]         [NATS JetStream]
 /v1/admin/*               gvos.> 事件（看板/实时）
 /v1/tenant/*
 /v1/stats /healthz
 /openapi.json
 /v1/recording/...
```

### 5.2 数据所有权

> **权威细则与产品形态（命名、是否拆双后台、灰区裁决、三问）见 [ADR-0002](adr/0002-console-core-domain-boundary.md)。** 本节为摘要；冲突时以 ADR 为准。

| 数据 | 权威系统 | console 可否自建副本 |
|---|---|---|
| 账户余额、费率、CDR、网关、风控、套餐、Webhook、core API Key、DID | **gvos-core** | 可缓存只读；**写必须经 core API** |
| 操作员账号、角色、菜单权限、登录会话、UI 偏好、导出任务元数据、console 操作审计、动钱幂等键 | **gvos-console** | 自有 PostgreSQL |
| Core 业务审计 vs Console 操作审计 | **双轨** | 各记各的；不合并废一侧 |
| 计费对账结果 | core / 运维 SQL | console 只展示或触发只读查询接口（若 core 后续提供） |

**禁止**：console-api 使用 core 的业务库连接串对 `accounts` / `balance_ledger` / `cdr` 等做写操作。  
**产品形态**：一套 `gvos-console`（`/ops` 员工 + `/portal` 租户）；不拆独立「管理后台 / 运营后台」仓库。

### 5.3 鉴权模型

1. **人对 console**：用户名密码（MVP）→ 签发 console JWT；密码 argon2id 存 console DB。
2. **console → core**：服务账号或按租户映射的 **core API Key**（`Authorization: Bearer …`），由 console 服务端持有，**永不下发到浏览器**。
3. **租户台**：console 用户绑定 `tenant_id`；BFF 使用该租户 scope 的 key 或 admin key + 强制 server-side 过滤（优先独立 tenant key）。
4. **禁止**前端直连 gvos-core（CORS/密钥双风险）；一律经 BFF。

### 5.4 与 core 契约

- 遵循 core：`docs/api-conventions.md`（错误包络、cursor 分页、幂等头）。
- 动钱接口（充值等）BFF **必须**生成并传递 `Idempotency-Key`（可用 UUID；同一用户重复提交复用同一 key 直至成功响应）。
- 错误展示：优先展示 `error.code` + 可读 `message`；网络层错误与 core 5xx 区分文案。
- OpenAPI：启动时或构建时拉取 core `/openapi.json` 生成/校验客户端（推荐 oapi-codegen 或手写 typed client，禁止散落裸 `http.Get`）。

### 5.5 技术选型（锁定）

| 项 | 选择 | 说明 |
|---|---|---|
| 前端 | Vue 3 + TS + Vite + **Arco Design Pro Vue** | 布局、权限路由、ProTable、ProForm |
| 后端 | Go 1.22+；**`net/http`（推荐）或 Gin** | 单进程 `console-api`（BFF + 认证/RBAC/审计）；按 `internal/` 模块划分，**不**引入 Kratos/go-zero 等微服务框架 |
| console DB | PostgreSQL 16 | 仅 console 域表 |
| 缓存（可选） | Redis | 会话、导出任务状态；非必须 MVP |
| 部署 | Docker Compose 可与 core 同网；K8s Service | 配置 `GVOS_CORE_BASE_URL`、`GVOS_CORE_API_KEY` |

**为何不上微服务框架**：console 是 core 的消费者与运营 UI 后端，无独立多服务扩缩诉求；框架脚手架成本高于收益。若未来拆出独立 worker/通知进程且需要统一治理，再单独立项评估 Kratos/go-zero，并修订本 PRD。  
HTTP 路由库二选一即可（`net/http` 与 Gin **不要**混用）；选定后写进 README 与 AGENTS.md。

---

## 6. 功能范围总览

详细条目、字段、验收见 [functional-spec.md](functional-spec.md)。此处为产品层分组与优先级。

### 6.1 P0 — MVP（必须首版交付）

| 模块 | 说明 |
|---|---|
| 认证与 RBAC | 登录登出、角色、菜单权限、路由守卫 |
| 工作台 | 聚合 `/v1/stats` 与关键健康 |
| 账户 | 列表/创建/详情；树形若 API 支持则展示 |
| 充值 | 调账 UI + 幂等 + 二次确认 |
| 费率 | 列表/upsert |
| 网关 | 列表/全量替换语义的安全编辑/删除 |
| CDR | 条件查询、cursor 翻页、基础导出 |
| 录音 | 全局开关；按 call_id 拉轨回放 |
| 风控规则 | 查看/整组替换（高危确认） |
| 黑名单 | CRUD |
| IP 准入 | CRUD；清空需 confirm |
| 套餐 | 列表/定义；用量查询 |
| 注册镜像 | 只读列表 |
| 系统：core API Key 管理 | 创建/列表/吊销（超管） |
| Console 操作审计 | 记录谁在何时做了什么（至少写操作） |
| BFF 基础设施 | 统一代理、错误映射、健康检查、配置 |

### 6.2 P1 — 运营增强

| 模块 | 说明 |
|---|---|
| 报表中心 | reports / rollup / views |
| Webhook 管理 | admin + 投递状态（若 core 有） |
| AXB | 绑定管理 |
| 强制拆线 | 单通/按账户（需 core 能力或经 teardown 管理接口；若暂缺则登记缺口） |
| 租户门户 | `/portal` 全套 P0 只读+有限写 |
| 批量导入 | 费率/账户 CSV（异步任务） |
| 高级导出 | 大批量 CDR 异步导出 |

### 6.3 P2 — 可观测与体验

| 模块 | 说明 |
|---|---|
| 实时看板 | NATS 或 WS 推送活呼/告警 |
| 告警中心 | 对接 Prometheus Alertmanager 或 core 事件 |
| 配置发布预览 | diff + 确认后提交 |
| 白标 / 多语言 | 后期 |
| OIDC/SSO | 后期 |

---

## 7. 非功能需求（NFR）

| ID | 类别 | 要求 |
|---|---|---|
| NFR-1 | 安全 | 密码哈希；HTTPS 生产强制；密钥仅服务端；CSP 基础；防 CSRF（Cookie 方案时） |
| NFR-2 | 权限 | 前后端双重鉴权；前端藏菜单不够，BFF 必须校验 permission |
| NFR-3 | 审计 | 所有写操作记审计：actor、action、resource、request_id、结果、IP |
| NFR-4 | 可用性 | console 宕机不影响通话与计费（core 独立） |
| NFR-5 | 性能 | 列表页 P95 < 2s（依赖 core）；BFF 自身开销 < 50ms（不含 core） |
| NFR-6 | 兼容 | 支持现代 Chromium / Firefox / Safari 近两个大版本 |
| NFR-7 | 可维护 | OpenAPI/类型化 client；目录与 FR 可追溯；中英文代码注释按团队规范 |
| NFR-8 | 可部署 | 提供 Dockerfile + compose 示例；配置全走环境变量 |
| NFR-9 | 可观测 | `/healthz`；结构化日志；可选 metrics |
| NFR-10 | 品牌 | 产品名 **gvos**（无横杠）；UI 文案禁止「G-VOS」 |

---

## 8. 里程碑建议

| 里程碑 | 内容 | 退出标准 |
|---|---|---|
| **M0** 脚手架 | monorepo 或双目录：`web/` + `api/`；CI lint/test；连上 core 的 hello | 登录页可开；BFF 能打通 `/healthz` 与一轮 authenticated admin 调用 |
| **M1** P0 业务 | functional-spec 中所有 P0 FR | 验收清单全绿；spike ui 可标注 deprecated |
| **M2** 租户门户 + P1 主项 | 报表、Webhook、AXB、导出任务 | 两类角色 UAT 通过 |
| **M3** 实时与硬化 | NATS 看板、OIDC 预留、压测与安全基线 | 可随 gvos 生产交付打包 |

---

## 9. 依赖与风险

| 风险 | 影响 | 缓解 |
|---|---|---|
| core 某管理能力仅有 API 无细字段文档 | UI 字段不清 | 以 `/openapi.json` + 代码/fixture 为准；缺口提 core issue |
| 强制拆线无独立 admin HTTP | P1 拆线页阻塞 | M1 可先做「展示 live + 指引」；或向 core 提 `POST /v1/admin/calls/{id}/teardown` |
| 网关/费率 PUT 是整组替换 | 误操作风险高 | UI 必须 diff/确认；权限仅超管/运维 |
| 多租户运营视图 | admin API 若未按 tenant 过滤 | BFF 显式传参；缺则登记 core 增强 |
| Arco Pro 模板与定制冲突 | 工期 | 以 Pro 布局+权限体系为准，少改基础设施 |

---

## 10. 验收总则

1. 每个 FR 在 [functional-spec.md](functional-spec.md) 有独立验收条目；未列 FR 不视为 MVP 范围。
2. 安全：浏览器 Network 面板不可见 core API Key；租户用户无法通过改请求访问他租户数据（BFF 单测 + 手工越权测）。
3. 动钱：连续双击充值只产生一笔有效调账（幂等）。
4. 回归：对 core 的契约测试（或录制 fixture）在 CI 可跑（可用 mock core）。
5. 文案与 README 品牌为 **gvos**。

---

## 11. 附录

### 11.1 相关文档（gvos-core）

- `docs/api-conventions.md` — 鉴权/错误/分页/幂等
- `docs/api-roadmap.md` — 五平面模型
- `docs/02-architecture.md` — 总体架构
- `docs/operations-manual.md` — 运维与对账不变量
- `docs/competitive-analysis-vos-sbc.md` — 竞品能力对照
- `docs/edge-deps-fork-strategy.md` — 边缘依赖（与 console 弱相关）
- core `GET /openapi.json` — 运行时权威接口表

### 11.2 术语

| 术语 | 含义 |
|---|---|
| core | gvos-core 控制面 |
| BFF | console-api，后端聚合层 |
| 运营台 / Ops | 部署方管理界面 |
| 租户台 / Portal | 租户自助界面 |
| 动钱 | 改变余额或产生账本记录的操作 |

### 11.3 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版定稿，供智能体/研发按 FR 实现 |
| v1.1 | 2026-11-22 | 后端改为轻量 BFF（net/http 或 Gin），不引入微服务框架 |
| v1.2 | 2026-11-22 | 补齐技术方案 / 库表与缓存 / 数据结构 / 时序图，形成完整开发交接包 |
