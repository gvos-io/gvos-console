# 真 core Admin 冒烟

脚本：[`scripts/smoke-core-admin.ps1`](../scripts/smoke-core-admin.ps1)

覆盖：`healthz`、账户 `roots`/`q`（双键 `items`+`accounts`）、`POST .../teardown`、webhook 列表与 deliveries、`openapi.json`。

## 最近一次结果

| 字段 | 值 |
|---|---|
| 时间 | 2026-11-27 |
| 目标 | `http://127.0.0.1:28081`（gvos-core 内存 demo，`GVOS_ADMIN_TOKEN` 注入） |
| 结果 | **SMOKE OK** · pass=7 fail=0 |
| 产物 | `docs/smoke-core-admin-latest.json` |

要点：

- `accounts?roots=1` 返回 dual keys；`q=demo` 可过滤
- teardown 对不存在 call 仍 `202 accepted`（事件发布语义）
- deliveries 在无订阅时返回空列表（不要求先造 webhook；创建受 SSRF https 公网门禁）

## 用法

```powershell
$env:GVOS_CORE_BASE_URL='http://127.0.0.1:28081'
$env:GVOS_CORE_API_KEY='gvos_admin_...'
powershell -File scripts/smoke-core-admin.ps1 -OutFile docs/smoke-core-admin-latest.json
```

已设置的环境变量优先于 `api/.env`，避免本地密钥被文件覆盖。
