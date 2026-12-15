# 冻结特性清单（2026-12）

以下三处属于超前建设（能力已实现但当前交付形态用不上），经决策**保留但冻结演进**：不删除、不新增功能、不修复非安全类缺陷；仅安全漏洞可修。

## 1. 工单 / CRM（审批链路的 tickets / notes 部分）

- 位置：`api/internal/server/approvals.go`（tickets / account notes；充值审批 approvals 本体不冻结）、路由 `app.go` 的 `/ops/tickets*` 与 `/ops/accounts/{id}/notes*`、前端 `web/src/views/ops/Approvals.vue` 对应页签。
- 现状：功能完整可用，但无实际运营流程消费工单/CRM 数据。
- 解冻条件：运营侧提出正式工单/客户跟进流程需求并排期。

## 2. 告警中心（alerts 链路）

- 位置：`api/internal/server/alerts.go`（`POST /api/v1/alerts/ingest` 摄取 + `GET /api/v1/alerts` 查询）、迁移 `004_alerts.sql`、前端 `web/src/views/ops/Alerts.vue` 与实时看板告警推送。
- 现状：摄取端点为预建（`CONSOLE_ALERT_SECRET` 门禁、fail-closed）；当前部署物 `deploy/docker-compose.yml` 只有 postgres/api/web，**不含 Alertmanager**，链路无真实生产者。
- 解冻条件：部署物中出现 Alertmanager（或等价的告警生产者）接入。

## 3. 白标机制

- 位置：`web/src/config/brand.ts`（品牌名/色/logo/域名，`window.__GVOS_*__` + localStorage 覆盖）及 System 页「白标外观」表单。
- 现状：机制可用，但产品未启动渠道化/多品牌售卖，无消费方。
- 解冻条件：PRD 渠道化（多品牌交付）排期启动。

---
维护约定：解冻任一项时更新本文件并注明日期；新增超前建设特性时应同步登记于此。
