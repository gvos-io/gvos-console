# Lightweight console load baseline (login + authenticated proxy read).
# Env: CONSOLE_BASE_URL, CONSOLE_ADMIN_USER, CONSOLE_ADMIN_PASS
param(
  [string]$BaseUrl = $(if ($env:CONSOLE_BASE_URL) { $env:CONSOLE_BASE_URL } else { 'http://127.0.0.1:8080' }),
  [string]$User = $(if ($env:CONSOLE_ADMIN_USER) { $env:CONSOLE_ADMIN_USER } else { 'admin' }),
  [string]$Pass = $(if ($env:CONSOLE_ADMIN_PASS) { $env:CONSOLE_ADMIN_PASS } else { 'admin12345' }),
  [int]$Concurrency = 8,
  [int]$DurationSec = 5,
  [string]$OutFile = 'docs/load-baseline-latest.json'
)

$ErrorActionPreference = 'Continue'

function Percentile([double[]]$samples, [double]$p) {
  if (-not $samples -or $samples.Count -eq 0) { return 0 }
  $sorted = @($samples | Sort-Object)
  $idx = [Math]::Min($sorted.Count - 1, [int][Math]::Floor(($sorted.Count - 1) * $p))
  return [Math]::Round([double]$sorted[$idx], 2)
}

function Login-Token {
  $uri = $BaseUrl.TrimEnd('/') + '/api/v1/auth/login'
  $body = @{ username = $User; password = $Pass } | ConvertTo-Json -Compress
  $resp = Invoke-RestMethod -Uri $uri -Method POST -ContentType 'application/json' -Body $body
  $t = $resp.access_token
  if (-not $t) { $t = $resp.token }
  if (-not $t) { throw 'login returned no token' }
  return [string]$t
}

function Measure-Load {
  param(
    [string]$Name,
    [scriptblock]$Action,
    [int]$Workers,
    [int]$Seconds
  )
  $bag = [System.Collections.Concurrent.ConcurrentBag[object]]::new()
  $deadline = [DateTime]::UtcNow.AddSeconds($Seconds)
  $runspacePool = [runspacefactory]::CreateRunspacePool(1, $Workers)
  $runspacePool.Open()
  $pipes = @()
  for ($i = 0; $i -lt $Workers; $i++) {
    $ps = [powershell]::Create().AddScript({
      param($Deadline, $Action, $Bag)
      while ([DateTime]::UtcNow -lt $Deadline) {
        $sw = [System.Diagnostics.Stopwatch]::StartNew()
        $ok = $true
        try { & $Action } catch { $ok = $false }
        $sw.Stop()
        $Bag.Add([pscustomobject]@{ ms = $sw.Elapsed.TotalMilliseconds; ok = $ok }) | Out-Null
      }
    }).AddArgument($deadline).AddArgument($Action).AddArgument($bag)
    $ps.RunspacePool = $runspacePool
    $pipes += [pscustomobject]@{ ps = $ps; handle = $ps.BeginInvoke() }
  }
  foreach ($p in $pipes) {
    $p.ps.EndInvoke($p.handle) | Out-Null
    $p.ps.Dispose()
  }
  $runspacePool.Close()
  $runspacePool.Dispose()

  $rows = @($bag)
  $lat = @($rows | ForEach-Object { [double]$_.ms })
  $okN = @($rows | Where-Object { $_.ok }).Count
  $errN = $rows.Count - $okN
  [ordered]@{
    name = $Name
    concurrency = $Workers
    duration_sec = $Seconds
    requests = $rows.Count
    ok = $okN
    err = $errN
    error_rate = if ($rows.Count -eq 0) { 0 } else { [Math]::Round($errN / $rows.Count, 4) }
    p50_ms = Percentile $lat 0.50
    p95_ms = Percentile $lat 0.95
    rps = if ($Seconds -le 0) { 0 } else { [Math]::Round($rows.Count / $Seconds, 2) }
  }
}

Write-Host "Warm login $BaseUrl ..."
$token = Login-Token

$loginAction = {
  $uri = $using:BaseUrl.TrimEnd('/') + '/api/v1/auth/login'
  $body = (@{ username = $using:User; password = $using:Pass } | ConvertTo-Json -Compress)
  $null = Invoke-RestMethod -Uri $uri -Method POST -ContentType 'application/json' -Body $body
}

$proxyAction = {
  $uri = $using:BaseUrl.TrimEnd('/') + '/api/v1/ops/accounts?limit=20'
  $null = Invoke-RestMethod -Uri $uri -Headers @{ Authorization = "Bearer $($using:token)" }
}

# $using only works in nested scriptblocks under jobs; bind closures manually.
$loginAction = [scriptblock]::Create(@"
  `$uri = '$($BaseUrl.TrimEnd('/'))/api/v1/auth/login'
  `$body = (@{ username = '$User'; password = '$Pass' } | ConvertTo-Json -Compress)
  `$null = Invoke-RestMethod -Uri `$uri -Method POST -ContentType 'application/json' -Body `$body
"@)
$proxyAction = [scriptblock]::Create(@"
  `$uri = '$($BaseUrl.TrimEnd('/'))/api/v1/ops/accounts?limit=20'
  `$null = Invoke-RestMethod -Uri `$uri -Headers @{ Authorization = 'Bearer $token' }
"@)

$scenarios = @(
  (Measure-Load -Name 'login' -Action $loginAction -Workers $Concurrency -Seconds $DurationSec),
  (Measure-Load -Name 'proxy_accounts' -Action $proxyAction -Workers $Concurrency -Seconds $DurationSec)
)

$summary = [ordered]@{
  time = (Get-Date).ToString('o')
  base_url = $BaseUrl
  concurrency = $Concurrency
  duration_sec = $DurationSec
  scenarios = $scenarios
}
$outPath = if ([System.IO.Path]::IsPathRooted($OutFile)) { $OutFile } else { Join-Path (Split-Path $PSScriptRoot -Parent) $OutFile }
$dir = Split-Path $outPath -Parent
if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir | Out-Null }
($summary | ConvertTo-Json -Depth 6) | Set-Content -Path $outPath -Encoding utf8
Write-Host ($summary | ConvertTo-Json -Depth 6)
Write-Host "LOAD BASELINE → $outPath"
