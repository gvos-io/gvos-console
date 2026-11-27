# Console 安全基线清单

对照 M3 退出标准：登录锁定、会话吊销、越权、幂等、密钥不泄漏。默认在本地 mock/core + BFF 上人工或脚本核对，结果记入 `implementation-status.md`。

| ID | 检查项 | 期望 | 如何验证 |
|---|---|---|---|
| SEC-01 | 登录失败锁定 | 连续失败达阈值后 429/锁定，成功登录清零 | `scripts/security-baseline.ps1` 或手工 |
| SEC-02 | Refresh / JTI 吊销 | 登出后 refresh 与旧 access 不可用 | 登录 → 登出 → 带旧 token 调 `/api/v1/me` → 401 |
| SEC-03 | 角色越权 | finance 等无写权限角色访问写接口 403 | 用非 admin 角色调 `POST .../topup` / `PUT .../rates` |
| SEC-04 | 运营/租户面互斥 | portal token 不可进 `/api/v1/ops/*`；ops 不可进 portal 写面 | 交叉调用 → 403 |
| SEC-05 | 充值幂等 | 同 Idempotency-Key + 同 body 只生效一次；异 body → 409 | 双击/重放 topup |
| SEC-06 | Core API Key 不出前端 | 浏览器网络面板无 `GVOS_CORE_API_KEY`；仅 BFF→core | DevTools + 代理日志 |
| SEC-07 | Webhook SSRF | `http://` / localhost / 私网 URL 创建失败 | `POST /ops/webhooks` 用非法 URL → 400 |
| SEC-08 | 危险配置确认 | IP 准入清空需 `confirm_empty`；否则 409 | 见 FR-IP-001 实测记录 |
| SEC-09 | API Key 明文一次 | 创建响应后列表仅前缀；吊销立即 401 | Keys 页 + 吊销后探测 |
| SEC-10 | 审计覆盖写操作 | topup / decide / ticket / key 吊销等有 audit 行 | `GET /api/v1/audit?action=` |

## 压测基线（轻量）

脚本：[`scripts/load-baseline.ps1`](../scripts/load-baseline.ps1)

| 场景 | 目标 | 口径 |
|---|---|---|
| 登录 | `POST /api/v1/auth/login` | 并发 N、持续 T 秒；记录 p50/p95/错误率 |
| 代理读 | `GET /api/v1/ops/accounts`（需 token） | 同上；CORE_UNAVAILABLE 单独计数 |
| 导出触发 | `POST` CDR 全量导出任务 | 低并发，确认不 5xx |

本地默认 `N=10`、`T=5`，结果写入 `docs/load-baseline-latest.json`。
