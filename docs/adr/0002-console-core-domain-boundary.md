# ADR-0002：gvos-console ↔ gvos-core 领域边界与产品形态

**状态**：已接受（2026-11-26）  
**关联**：[PRD §5.2](../PRD.md) · [data-model §1](../data-model.md) · [AGENTS.md 硬约束](../../AGENTS.md) · 上游 [gvos-core ADR-0005](../../../gvos-core/docs/adr/0005-bounded-contexts.md)

---

## 背景

平台仍处初步开发与设计阶段。已出现（并将反复出现）三类问题：

1. **命名**：产品叫 `gvos-admin` 还是 `gvos-console`？是否与 core 的 `/v1/admin/*` 混淆？
2. **产品拆分**：是否做成「管理后台（运维/开发/技术支持）」+「运营后台（财务/销售/管理层）」两个系统？
3. **数据权威**：哪些表必须在 core，哪些可以只存在 console？灰区（审计、告警、Webhook、API Key、任务、人账号）如何默认裁决？

若不提前写死原则，后续极易出现：console 镜像账务表、双写对账地狱、过早拆仓导致两套 IAM，或把 core 污染成「第二个后台单体」。

本 ADR 在五轮推演（运行时权威 / 产品角色 / 失败模式 / 演进阶段 / 可执行判定规则）后定稿，作为跨仓边界的权威表述。

---

## 备选项

### A. 产品命名与形态

| 选项 | 评价 |
|---|---|
| ① 改名 `gvos-admin`，一个 UI | ❌ 与 core Admin API（`/v1/admin/*`）撞名；外人易当成控制面 API |
| ② 拆两个独立产品/仓库（管理后台 + 运营后台） | ❌ 现阶段过早：双登录、双 RBAC、双审计、双发版；财务与运维常共查同一账户/网关 |
| ③ **保留 `gvos-console`：一套产品、两入口、角色视图（选定）** | ✅ 员工 `/ops` + 租户 `/portal`；员工侧用 RBAC/默认首页区分技术视角与经营视角，不拆仓 |
| ④ 浏览器直连 core + 薄静态页 | ❌ 密钥下发、无统一人审计；已由硬约束禁止 |

### B. 数据权威

| 选项 | 评价 |
|---|---|
| ① 业务数据全部只在 core；console 零自有库 | ❌ 人账号、RBAC、导出任务、UI 偏好会污染控制面；console 发布绑死 core |
| ② 在 console 建 accounts/CDR/rates 权威或长期镜像 | ❌ 双写；账不平说不清；违反「零计费语义复刻」 |
| ③ **双域：运行时权威在 core；人机/工作流权威在 console（选定）** | ✅ 通话仍可在 console 宕机时继续；人机迭代不绑架控制面 |
| ④ 合并双审计为一张表（只留一边） | ❌ 丢掉「非 UI 变更」或丢掉「操作员行为」之一；合规需要双轨 |

---

## 决定

### 1. 产品名与形态

- **产品名 / 仓库名**：`gvos-console`（对外可称 gvos Console）。
- **禁止**将人机产品命名为 `gvos-admin`。core 的管理 HTTP 继续称为 **Admin API**（`/v1/admin/*`）。
- **一个 console 进程与前端工程**，两个入口：
  - `/ops` — 部署方员工（技术支持 ∪ 运维 ∪ 财务 ∪ 销售 ∪ 管理层），靠 **RBAC + 菜单分组 +（可选）角色默认首页** 区分视角
  - `/portal` — 租户自助（数据隔离；与员工面互斥）
- **现阶段不**拆「管理后台 / 运营后台」两个仓库或两套部署。若未来前端体量极大，可同仓多应用（如 `apps/ops` / `apps/biz`）仍共用 BFF；触发条件需另开 ADR。
- 架构类比（口语可用，非官方隐喻）：近似 **APISIX Admin API + Dashboard**——控制面 API 在 core，Dashboard 在 console；领域是话务/计费，不是网关插件模型，**禁止照搬 APISIX 配置心智**。

```
gvos-core                 # 控制面：运行时 + Admin/Tenant API + NATS
gvos-console              # 唯一人机产品
  ├─ web + console-api    # 单 BFF；浏览器永不持有 GVOS_CORE_API_KEY
  ├─ /ops                 # 员工：技术视图 ∪ 经营视图（RBAC）
  └─ /portal              # 租户
```

### 2. 权威归属总则（三问，按序）

新功能、新表、新缓存进仓前必须过：

1. **通话 / 计费 / 路由运行时需要读它吗？** → 是则权威在 **gvos-core**
2. **它错了或丢了会导致账不平、路由错、风控失效吗？** → 是则权威在 **gvos-core**
3. **它只描述「谁在后台如何操作 / 协作 / 展示」吗？** → 是则权威在 **gvos-console**

任一判定落入 core，则 **禁止** 在 console 再建权威副本（允许短 TTL 只读缓存；缓存失效不得影响正确性）。  
金额、通话状态、费率、路由、风控规则：**禁止** 以 console 为权威。

### 3. 权威归属表

| 数据 | 权威 | console 角色 |
|---|---|---|
| 账户余额、ledger、费率、网关/LCR、路由 | core | UI 代理；写必须经 core HTTP |
| CDR、录音元数据、套餐定义与用量 | core | 查询/导出触发；导出**内容**来自 core |
| 风控规则、黑名单、IP 准入、DID、AXB | core | UI 代理 |
| Webhook 订阅与投递记录 | core | UI 代理；投递日志/重放以 core API 为准，禁止 console 副本当权威 |
| Core API Key | core | UI 代理管理；密钥明文/hash 不落 console 库 |
| 操作员账号、角色、权限、登录会话、UI 偏好 | **console** | 自有 PG |
| Console 操作审计（谁在 UI/BFF 做了什么） | **console** | 自有 PG |
| Core 业务审计（配置/账务等变更事实） | **core** | 可只读展示；**双轨保留**，不合并废一侧 |
| 异步任务元数据（导出/导入任务状态、文件索引） | **console** | 任务状态在 console；数据源在 core |
| 动钱幂等键（人对 UI 的重复提交） | **console** | BFF 层；仍须向 core 传 `Idempotency-Key` |
| Alertmanager 等运维告警入库 | **console** | 与 core 风控事件分开展示或明确标注来源 |
| 充值审批流、销售跟进备注、工单（若做） | **console** | 批准后的账务动作仍调 core；不在 console 改余额 |

### 4. 身份模型（双身份是特性）

- **Console 用户** ≠ **Core 账户 / SIP 终端**。
- 门户用户通过 `console_users.tenant_id`（及必要的 account 绑定）映射到 core 租户作用域。
- **禁止**把 console IAM 下沉进 core 替代本仓用户表；**禁止**幻想「一张 user 表打通人与线路」。

### 5. 集成硬约束（重申）

1. console 只经 **HTTP / NATS** 消费 core；禁止直连 core 业务库写账务/CDR/费率等。
2. 浏览器禁止持有 `GVOS_CORE_API_KEY` / `X-GVOS-Internal`；禁止直调 `/v1/call/*`、`/v1/internal/*`。
3. console **零**计费语义复刻（步长、锁定、进位以 core 为准）。
4. 缺口登记 [gaps.md](../gaps.md)，禁止用旁路写库「先做起来」。

### 6. 明确延期（有意不做）

- 不拆 `gvos-admin` / `gvos-ops-biz` 等第二个人机仓库
- 不在 console 建 accounts / cdr / rates / gateways 权威或长期镜像表
- 不把人账号体系迁入 core
- 不以「像不像 APISIX Dashboard」为验收标准；以本 ADR + FR 为准

---

## 后果

### 正面

- 实现与评审有单一边界文档；新 FR / 新表可对照三问与归属表
- 控制面保持可独立运行；人机面可独立迭代 IAM、任务、审批
- 员工侧技术/经营差异用视图解决，避免过早拆仓

### 代价与纪律

- 审计、告警存在双轨，产品文案与查询入口必须标明来源（core vs console）
- Webhook / API Key / 套餐等页在 console 仅为代理 UI，文档与代码注释须写清「权威在 core」
- 跨仓变更：core 新增运行时配置 → 先 OpenAPI，再 console 代理；不可先在 console 落业务表

### 修订方式

- 若未来满足「独立扩容 / 团队边界 / 合规强制物理隔离」等触发器，另开 ADR 评估同仓多应用或拆仓；**本 ADR 被取代前，默认不拆**
- 灰区新实体未列出时：先按三问裁决，再补一行到本 ADR「权威归属表」（小步修订，不另起炉灶）

---

## 落地检查清单（PR / 设计评审）

- [ ] 新表在 console 还是 core？三问结论写进 PR 描述  
- [ ] 若写 core：是否仅经 HTTP/NATS？有无业务库连接串？  
- [ ] 若写 console：是否避免余额/费率/CDR/网关等权威字段？  
- [ ] 审计落在哪一侧？是否需要两侧都记？  
- [ ] UI 是否误把代理资源写成「本系统配置」文案？  
