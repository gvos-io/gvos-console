# Smoke against a running gvos-core Admin API (not mock).
# Usage:
#   $env:GVOS_CORE_BASE_URL='http://127.0.0.1:8080'
#   $env:GVOS_CORE_API_KEY='...'
#   powershell -File scripts/smoke-core-admin.ps1

$ErrorActionPreference = 'Stop'
$base = $env:GVOS_CORE_BASE_URL
$key = $env:GVOS_CORE_API_KEY
if (-not $base -or -not $key) {
  Write-Host 'SKIP: set GVOS_CORE_BASE_URL and GVOS_CORE_API_KEY'
  exit 0
}
$base = $base.TrimEnd('/')
$h = @{ Authorization = "Bearer $key"; 'Content-Type' = 'application/json' }

Write-Host "== accounts (roots) =="
$acc = Invoke-RestMethod -Headers $h -Uri "$base/v1/admin/accounts?roots=1&q=" -Method GET
$n = if ($acc.items) { $acc.items.Count } elseif ($acc.accounts) { $acc.accounts.Count } else { 0 }
Write-Host "accounts=$n"

Write-Host "== teardown =="
try {
  $tear = Invoke-RestMethod -Headers $h -Uri "$base/v1/admin/calls/smoke-call-1/teardown" -Method POST -Body '{"reason":"smoke"}'
  Write-Host ("teardown status=" + $tear.status)
} catch {
  Write-Host ("teardown: " + $_.Exception.Message)
  throw
}

Write-Host "== webhook deliveries (first sub if any) =="
$hooks = Invoke-RestMethod -Headers $h -Uri "$base/v1/admin/webhooks" -Method GET
$subs = @()
if ($hooks.items) { $subs = $hooks.items } elseif ($hooks.webhooks) { $subs = $hooks.webhooks }
if ($subs.Count -gt 0) {
  $sid = $subs[0].id
  $d = Invoke-RestMethod -Headers $h -Uri "$base/v1/admin/webhooks/$sid/deliveries?limit=5" -Method GET
  $dn = if ($d.items) { $d.items.Count } else { 0 }
  Write-Host "deliveries for $sid = $dn"
} else {
  Write-Host 'no webhook subscriptions; deliveries list skipped'
}

Write-Host 'SMOKE OK'
