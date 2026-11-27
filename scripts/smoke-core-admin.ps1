# Smoke against a running gvos-core Admin API (not mock).
#
# Usage:
#   $env:GVOS_CORE_BASE_URL='http://127.0.0.1:28081'
#   $env:GVOS_CORE_API_KEY='gvos_admin_...'
#   powershell -File scripts/smoke-core-admin.ps1
#
# Optional: -EnvFile path\to\.env  (loads GVOS_CORE_* lines)
# Exit 0 = OK or intentional SKIP; exit 1 = failure.

param(
  [string]$EnvFile = '',
  [string]$OutFile = ''
)

$ErrorActionPreference = 'Stop'
$failed = @()
$passed = @()

function Load-EnvFile([string]$path) {
  if (-not (Test-Path $path)) { return }
  Get-Content $path | ForEach-Object {
    $line = $_.Trim()
    if (-not $line -or $line.StartsWith('#')) { return }
    $i = $line.IndexOf('=')
    if ($i -lt 1) { return }
    $k = $line.Substring(0, $i).Trim()
    $v = $line.Substring($i + 1).Trim().Trim('"').Trim("'")
    if ($k -in @('GVOS_CORE_BASE_URL', 'GVOS_CORE_API_KEY') -and -not [string]::IsNullOrWhiteSpace($v)) {
      # Do not clobber vars already set in the shell / CI.
      $cur = [Environment]::GetEnvironmentVariable($k)
      if ([string]::IsNullOrWhiteSpace($cur)) {
        Set-Item -Path "Env:$k" -Value $v
      }
    }
  }
}

if ($EnvFile) { Load-EnvFile $EnvFile }
elseif (Test-Path (Join-Path $PSScriptRoot '..\api\.env')) {
  Load-EnvFile (Join-Path $PSScriptRoot '..\api\.env')
}

$base = $env:GVOS_CORE_BASE_URL
$key = $env:GVOS_CORE_API_KEY
if (-not $base -or -not $key) {
  Write-Host 'SKIP: set GVOS_CORE_BASE_URL and GVOS_CORE_API_KEY (or pass -EnvFile)'
  exit 0
}
$base = $base.TrimEnd('/')
$h = @{ Authorization = "Bearer $key"; 'Content-Type' = 'application/json' }

function Ok([string]$name, [string]$detail) {
  $script:passed += $name
  Write-Host ("PASS  {0}  {1}" -f $name, $detail)
}
function Fail([string]$name, [string]$detail) {
  $script:failed += $name
  Write-Host ("FAIL  {0}  {1}" -f $name, $detail)
}

function Invoke-Json([string]$method, [string]$path, [string]$body = $null) {
  $uri = "$base$path"
  if ($body) {
    return Invoke-RestMethod -Headers $h -Uri $uri -Method $method -Body $body
  }
  return Invoke-RestMethod -Headers $h -Uri $uri -Method $method
}

Write-Host "smoke target: $base"
Write-Host ''

# 1) health
try {
  $hz = Invoke-WebRequest -Uri "$base/healthz" -UseBasicParsing -TimeoutSec 5
  if ($hz.StatusCode -eq 200) { Ok 'healthz' $hz.Content.Trim() } else { Fail 'healthz' "status $($hz.StatusCode)" }
} catch { Fail 'healthz' $_.Exception.Message }

# 2) accounts list + filters
try {
  $acc = Invoke-Json GET '/v1/admin/accounts?roots=1'
  $list = @()
  if ($acc.items) { $list = @($acc.items) }
  elseif ($acc.accounts) { $list = @($acc.accounts) }
  $hasItems = $null -ne $acc.items
  $hasAccounts = $null -ne $acc.accounts
  Ok 'accounts.roots' ("count={0} dual_keys items={1} accounts={2}" -f $list.Count, $hasItems, $hasAccounts)

  $q = Invoke-Json GET '/v1/admin/accounts?q=demo'
  $ql = @()
  if ($q.items) { $ql = @($q.items) } elseif ($q.accounts) { $ql = @($q.accounts) }
  Ok 'accounts.q' ("q=demo count={0}" -f $ql.Count)
} catch { Fail 'accounts' $_.Exception.Message }

# 3) teardown
try {
  $tear = Invoke-Json POST '/v1/admin/calls/smoke-call-1/teardown' '{"reason":"smoke"}'
  if ($tear.status -eq 'accepted' -or $tear.call_id) {
    Ok 'teardown' ("status={0} call_id={1}" -f $tear.status, $tear.call_id)
  } else {
    Fail 'teardown' ($tear | ConvertTo-Json -Compress)
  }
} catch { Fail 'teardown' $_.Exception.Message }

# 4) webhooks + deliveries
try {
  $hooks = Invoke-Json GET '/v1/admin/webhooks'
  $subs = @()
  if ($hooks.items) { $subs = @($hooks.items) }
  elseif ($hooks.webhooks) { $subs = @($hooks.webhooks) }
  Ok 'webhooks.list' ("count={0}" -f $subs.Count)

  # Create needs a public https URL (SSRF gate). Smoke only lists
  # deliveries for an existing sub, or hits the empty-list path.
  $sid = 'smoke-no-sub'
  if ($subs.Count -gt 0) { $sid = $subs[0].id }
  $d = Invoke-Json GET "/v1/admin/webhooks/$sid/deliveries?limit=5"
  $dn = 0
  if ($d.items) { $dn = @($d.items).Count }
  elseif ($d.deliveries) { $dn = @($d.deliveries).Count }
  Ok 'webhooks.deliveries' ("sub={0} count={1}" -f $sid, $dn)
} catch { Fail 'webhooks' $_.Exception.Message }

# 5) openapi present
try {
  $oa = Invoke-WebRequest -Uri "$base/openapi.json" -UseBasicParsing -TimeoutSec 5
  if ($oa.StatusCode -eq 200 -and $oa.Content.Length -gt 100) {
    Ok 'openapi' ("bytes={0}" -f $oa.Content.Length)
  } else { Fail 'openapi' "empty" }
} catch { Fail 'openapi' $_.Exception.Message }

Write-Host ''
Write-Host ("summary: pass={0} fail={1}" -f $passed.Count, $failed.Count)

$report = @{
  at = (Get-Date).ToString('s')
  target = $base
  passed = $passed
  failed = $failed
  ok = ($failed.Count -eq 0)
}
if ($OutFile) {
  $dir = Split-Path -Parent $OutFile
  if ($dir -and -not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir | Out-Null }
  ($report | ConvertTo-Json -Depth 4) | Set-Content -Path $OutFile -Encoding UTF8
  Write-Host "wrote $OutFile"
}

if ($failed.Count -gt 0) { exit 1 }
Write-Host 'SMOKE OK'
exit 0
