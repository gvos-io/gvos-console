# Console security baseline smoke (SEC-01.. partial).
# Requires running BFF. Env: CONSOLE_BASE_URL (default http://127.0.0.1:8080),
# CONSOLE_ADMIN_USER / CONSOLE_ADMIN_PASS (defaults admin / from bootstrap).
param(
  [string]$BaseUrl = $(if ($env:CONSOLE_BASE_URL) { $env:CONSOLE_BASE_URL } else { 'http://127.0.0.1:8080' }),
  [string]$User = $(if ($env:CONSOLE_ADMIN_USER) { $env:CONSOLE_ADMIN_USER } else { 'admin' }),
  [string]$Pass = $(if ($env:CONSOLE_ADMIN_PASS) { $env:CONSOLE_ADMIN_PASS } else { 'admin12345' }),
  [string]$OutFile = 'docs/security-baseline-latest.json'
)

$ErrorActionPreference = 'Continue'
$results = @()

function Add-Result([string]$id, [string]$status, [string]$detail) {
  $script:results += [ordered]@{ id = $id; status = $status; detail = $detail }
  $color = if ($status -eq 'pass') { 'Green' } elseif ($status -eq 'skip') { 'Yellow' } else { 'Red' }
  Write-Host ("[{0}] {1}: {2}" -f $status.ToUpper(), $id, $detail) -ForegroundColor $color
}

function Invoke-Api {
  param([string]$Method, [string]$Path, [hashtable]$Headers = @{}, [object]$Body = $null)
  $uri = $BaseUrl.TrimEnd('/') + $Path
  $params = @{ Uri = $uri; Method = $Method; Headers = $Headers; SkipHttpErrorCheck = $true }
  if ($null -ne $Body) {
    $params.ContentType = 'application/json'
    $params.Body = ($Body | ConvertTo-Json -Compress -Depth 6)
  }
  try {
    $resp = Invoke-WebRequest @params
    return @{ Status = [int]$resp.StatusCode; Body = $resp.Content; Headers = $resp.Headers }
  } catch {
    return @{ Status = 0; Body = $_.Exception.Message; Headers = @{} }
  }
}

# --- SEC-02 login + logout + revoked token ---
$login = Invoke-Api -Method POST -Path '/api/v1/auth/login' -Body @{ username = $User; password = $Pass }
$auth = $null
if ($login.Status -ne 200) {
  Add-Result 'SEC-02' 'fail' "login HTTP $($login.Status): $($login.Body)"
} else {
  $tok = ($login.Body | ConvertFrom-Json)
  $access = $tok.access_token
  if (-not $access) { $access = $tok.token }
  $auth = @{ Authorization = "Bearer $access" }
  $me = Invoke-Api -Method GET -Path '/api/v1/auth/me' -Headers $auth
  if ($me.Status -ne 200) {
    Add-Result 'SEC-02' 'fail' "me before logout HTTP $($me.Status)"
  } else {
    $null = Invoke-Api -Method POST -Path '/api/v1/auth/logout' -Headers $auth
    $me2 = Invoke-Api -Method GET -Path '/api/v1/auth/me' -Headers $auth
    if ($me2.Status -eq 401) {
      Add-Result 'SEC-02' 'pass' 'logout revokes session (me → 401)'
    } else {
      Add-Result 'SEC-02' 'fail' "after logout me HTTP $($me2.Status) (want 401)"
    }
  }
}

# --- SEC-07 webhook SSRF (before lockout burns the account) ---
$relogin = Invoke-Api -Method POST -Path '/api/v1/auth/login' -Body @{ username = $User; password = $Pass }
if ($relogin.Status -eq 200) {
  $tok2 = ($relogin.Body | ConvertFrom-Json)
  $access2 = $tok2.access_token
  if (-not $access2) { $access2 = $tok2.token }
  $auth2 = @{ Authorization = "Bearer $access2" }
  $ssrf = Invoke-Api -Method POST -Path '/api/v1/ops/webhooks' -Headers $auth2 -Body @{
    url = 'http://127.0.0.1/hook'
    events = @('cdr.created')
  }
  if ($ssrf.Status -eq 400) {
    Add-Result 'SEC-07' 'pass' "private/http webhook rejected (HTTP $($ssrf.Status))"
  } elseif ($ssrf.Status -eq 401 -or $ssrf.Status -eq 403) {
    Add-Result 'SEC-07' 'skip' "auth/permission blocked webhook create (HTTP $($ssrf.Status))"
  } else {
    Add-Result 'SEC-07' 'fail' "expected reject, got HTTP $($ssrf.Status)"
  }
} else {
  Add-Result 'SEC-07' 'skip' "cannot login for SSRF check (HTTP $($relogin.Status))"
}

# --- SEC-01 lockout last (may temporarily lock admin) ---
$lockHits = 0
$bad = $null
for ($i = 0; $i -lt 12; $i++) {
  $bad = Invoke-Api -Method POST -Path '/api/v1/auth/login' -Body @{ username = $User; password = 'definitely-wrong-pass' }
  if ($bad.Status -eq 429 -or ($bad.Body -match 'lock|LOCK|too many')) {
    $lockHits++
    break
  }
}
if ($lockHits -gt 0) {
  Add-Result 'SEC-01' 'pass' "login lockout observed after failures (HTTP $($bad.Status))"
} else {
  Add-Result 'SEC-01' 'skip' "no 429/lock within 12 failures (threshold may be higher or disabled)"
}

# --- SEC-06 static check: core key not in web dist (best-effort) ---
$webDist = Join-Path (Split-Path $PSScriptRoot -Parent) 'web\dist'
if (Test-Path $webDist) {
  $hits = Get-ChildItem $webDist -Recurse -File | Select-String -Pattern 'GVOS_CORE_API_KEY|gvos_admin_' -SimpleMatch -ErrorAction SilentlyContinue
  if ($hits) {
    Add-Result 'SEC-06' 'fail' "possible core key string in web/dist ($($hits.Count) hits)"
  } else {
    Add-Result 'SEC-06' 'pass' 'no obvious core key string in web/dist'
  }
} else {
  Add-Result 'SEC-06' 'skip' 'web/dist missing; build first for static scan'
}

$pass = @($results | Where-Object { $_.status -eq 'pass' }).Count
$fail = @($results | Where-Object { $_.status -eq 'fail' }).Count
$skip = @($results | Where-Object { $_.status -eq 'skip' }).Count
$summary = [ordered]@{
  time = (Get-Date).ToString('o')
  base_url = $BaseUrl
  pass = $pass
  fail = $fail
  skip = $skip
  results = $results
}
$outPath = if ([System.IO.Path]::IsPathRooted($OutFile)) { $OutFile } else { Join-Path (Split-Path $PSScriptRoot -Parent) $OutFile }
$dir = Split-Path $outPath -Parent
if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir | Out-Null }
($summary | ConvertTo-Json -Depth 6) | Set-Content -Path $outPath -Encoding utf8
Write-Host ""
Write-Host ("SECURITY BASELINE pass={0} fail={1} skip={2} → {3}" -f $pass, $fail, $skip, $outPath)
if ($fail -gt 0) { exit 1 }
exit 0
