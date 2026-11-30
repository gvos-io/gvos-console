# gvos-console 功能时序图

| 字段 | 值 |
|---|---|
| 版本 | v1.1 |
| 状态 | 已定稿 |
| 日期 | 2026-11-30 |
| 格式 | 静态 SVG（由 `gvos-io.github.io/diagrams` 管线渲染）；源文件见该仓库 `diagrams/src/zh/console-seq-*.mmd` |
| 关联 FR | 见各节标题 |

---

## 1. 登录与鉴权（FR-PLAT-003 / 004）

![登录与鉴权时序](images/console-seq-login.svg)

---

## 2. 带 RBAC 的 BFF 读路径（示例：工作台 FR-DASH-001）

![BFF 读路径时序](images/console-seq-bff-read.svg)

---

## 3. 充值 / 调账（FR-ACCT-003）— 核心写路径

![充值调账时序](images/console-seq-topup.svg)

**不变式**：浏览器永不持有 `CORE_API_KEY`；双击确认若 Idempotency-Key 相同则不会双充。

---

## 4. 账户创建（FR-ACCT-002）

![账户创建时序](images/console-seq-account-create.svg)

---

## 5. CDR 查询与翻页（FR-CDR-001）

![CDR 查询时序](images/console-seq-cdr.svg)

---

## 6. 录音回放代理（FR-REC-002）

![录音回放时序](images/console-seq-recording.svg)

---

## 7. 危险配置：IP 准入清空（FR-IP-001）

![IP 准入清空时序](images/console-seq-ipallow.svg)

---

## 8. 网关整组替换（FR-GW-002）

![网关整组替换时序](images/console-seq-gateway.svg)

---

## 9. 租户门户隔离（FR-PORTAL-001）

![租户门户隔离时序](images/console-seq-portal.svg)

---

## 10. 异步 CDR 导出（FR-TASK-001，P1）

![异步 CDR 导出时序](images/console-seq-export.svg)

---

## 11. API Key 创建（FR-KEY-001）

![API Key 创建时序](images/console-seq-apikey.svg)

---

## 12. 系统上下文总览（部署期）

![系统上下文总览](images/console-seq-deploy.svg)

---

## 13. 实现时注意

1. 时序中的路径为逻辑路径；物理路由以实现为准，但**角色与密钥流向不可变**。  
2. 新增写操作必须补：RBAC → core 调用 → audit 三段。  
3. 若 core 增加 teardown admin API，在本文件追加「强制拆线」时序，并关闭 gaps.md 对应项。  
4. 改图：编辑 `gvos-io.github.io/diagrams/src/zh/console-seq-*.mmd`，执行 `node render.mjs console-seq-<name>`，产物会分发到本目录 `images/`。

---

## 14. 修订记录

| 版本 | 日期 | 说明 |
|---|---|---|
| v1.0 | 2026-11-22 | 首版：登录、BFF、充值、CDR、录音、IP、网关、门户、导出、Key |
| v1.1 | 2026-11-30 | 改为静态 SVG；源码迁入 diagrams 管线，classic 主题 |
