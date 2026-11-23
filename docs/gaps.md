# 与 gvos-core 的能力缺口

实现期维护。发现 core 无法支撑某 FR 时登记于此，**禁止**用直连 DB 等方式绕过。

| 日期 | 缺口 | 阻塞 FR | 建议的 core 变更 | 状态 | 备注 |
|---|---|---|---|---|---|
| 2026-11-22 | 无运营侧强制拆线 HTTP | FR-TEAR-001 | `POST /v1/admin/calls/{call_id}/teardown` | open | 现有 teardown 走 NATS `gvos.call.teardown` |
| | admin 账户列表的租户过滤/树形字段是否完整 | FR-ACCT-001/004 | 视 OpenAPI 实测 | open | 以 `/openapi.json` 与实响应为准 |
| | Webhook 投递日志/重放 API | FR-WH-001 增强 | 投递记录查询 | open | P1 可先做订阅 CRUD |
