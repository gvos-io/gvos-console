# 与 gvos-core 的能力缺口

实现期维护。发现 core 无法支撑某 FR 时登记于此，**禁止**用直连 DB 等方式绕过。

| 日期 | 缺口 | 阻塞 FR | 建议的 core 变更 | 状态 | 备注 |
|---|---|---|---|---|---|
| 2026-11-22 | 无运营侧强制拆线 HTTP | FR-TEAR-001 | `POST /v1/admin/calls/{call_id}/teardown` | mitigated | Console BFF：优先打 core HTTP；404 时经 `CONSOLE_NATS_URL` 发布 `gvos.call.teardown`。仍建议 core 补正式 Admin API |
| | admin 账户列表的租户过滤/树形字段是否完整 | FR-ACCT-001/004 | 视 OpenAPI 实测 | open | 以 `/openapi.json` 与实响应为准 |
| 2026-11-27 | Webhook 投递日志/重放 API | FR-WH-001 增强 | `GET /v1/admin/webhooks/{id}/deliveries` + 重放 | open | 表 `webhook_deliveries` 已有；Console UI 仅展示缺口提示，不做镜像 |
