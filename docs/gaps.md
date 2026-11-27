# 与 gvos-core 的能力缺口

实现期维护。发现 core 无法支撑某 FR 时登记于此，**禁止**用直连 DB 等方式绕过。

| 日期 | 缺口 | 阻塞 FR | 建议的 core 变更 | 状态 | 备注 |
|---|---|---|---|---|---|
| 2026-11-22 | 无运营侧强制拆线 HTTP | FR-TEAR-001 | `POST /v1/admin/calls/{call_id}/teardown` | **closed** | core 已提供 Admin teardown；console 仍保留 NATS 回退 |
| 2026-11-27 | Webhook 投递日志/重放 API | FR-WH-001 增强 | `GET .../deliveries` + replay | **closed** | core 落库 + Admin API；console Webhook 页已接 |
| | admin 账户列表的租户过滤/树形字段 | FR-ACCT-001/004 | `parent_id` / `roots` / `q` + `items` | **closed** | core 支持过滤；console 展示父账户与缩进 |
