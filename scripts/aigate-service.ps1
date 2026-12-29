param(
    [Parameter(Position = 0)]
    [ValidateSet('start', 'stop', 'restart', 'status')]
    [string]$Action = 'start',
    [string]$Listen = '127.0.0.1:8080'
)

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root 'bin\aigate.exe'
$data = Join-Path $root 'data'
$logs = Join-Path $root 'logs'
$pidFile = Join-Path $data 'aigate.pid'
$outLog = Join-Path $logs 'aigate.out.log'
$errLog = Join-Path $logs 'aigate.err.log'
$serviceLog = Join-Path $logs 'service.log'

function Write-AigateLog([string]$message) {
    $line = '[{0}] {1}' -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $message
    try { Add-Content -Path $serviceLog -Value $line -Encoding UTF8 } catch { }
    Write-Output $message
}

function Initialize-AigateDirs {
    New-Item -ItemType Directory -Force -Path $data, $logs | Out-Null
}

function Get-AigateHealthUrl([string]$listen) {
    $hostPart = '127.0.0.1'
    $port = '8080'
    if ($listen -match '^(.*):(\d+)$') {
        $h = $Matches[1].Trim('[', ']')
        $port = $Matches[2]
        if ($h -and $h -ne '0.0.0.0' -and $h -ne '::') { $hostPart = $h }
    }
    return ('http://{0}:{1}/healthz' -f $hostPart, $port)
}

function Test-AigateHealth([string]$listen) {
    try {
        $r = Invoke-WebRequest -Uri (Get-AigateHealthUrl $listen) -UseBasicParsing -TimeoutSec 2
        return ($r.StatusCode -eq 200 -and $r.Content -match '"status"\s*:\s*"ok"')
    } catch {
        return $false
    }
}

function Get-AigatePids {
    $found = @()
    if (Test-Path $pidFile) {
        $raw = Get-Content $pidFile -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($raw -match '^\d+$') {
            $p = Get-Process -Id ([int]$raw) -ErrorAction SilentlyContinue
            if ($p -and $p.ProcessName -eq 'aigate') { $found += $p.Id }
        }
    }
    $others = Get-Process -Name 'aigate' -ErrorAction SilentlyContinue
    foreach ($p in $others) {
        if ($found -notcontains $p.Id) { $found += $p.Id }
    }
    return $found
}

function Stop-Aigate {
    $pids = @(Get-AigatePids)
    if ($pids.Count -eq 0) {
        if (Test-Path $pidFile) { Remove-Item $pidFile -Force -ErrorAction SilentlyContinue }
        Write-AigateLog 'AIGate is not running.'
        return
    }
    foreach ($procId in $pids) {
        try {
            Stop-Process -Id $procId -Force -ErrorAction Stop
            Write-AigateLog ('Stopped AIGate process PID={0}' -f $procId)
        } catch {
            Write-AigateLog ('Could not stop PID={0}: {1}' -f $procId, $_.Exception.Message)
        }
    }
    for ($i = 0; $i -lt 30; $i++) {
        $left = @(Get-Process -Name 'aigate' -ErrorAction SilentlyContinue)
        if ($left.Count -eq 0) { break }
        Start-Sleep -Milliseconds 200
    }
    if (Test-Path $pidFile) { Remove-Item $pidFile -Force -ErrorAction SilentlyContinue }
}

function Start-Aigate {
    Initialize-AigateDirs
    if (-not (Test-Path $exe)) {
        Write-AigateLog ('ERROR: {0} not found. Build it with: go build -trimpath -ldflags "-s -w" -o bin\aigate.exe .' -f $exe)
        exit 1
    }
    $pids = @(Get-AigatePids)
    if ($pids.Count -gt 0) {
        Write-AigateLog ('AIGate is already running (PID={0}). Use restart.cmd to restart.' -f ($pids -join ','))
        return
    }
    if (Test-AigateHealth $Listen) {
        Write-AigateLog ('AIGate is already responding on {0} (started outside these scripts). Use restart.cmd to manage it.' -f $Listen)
        return
    }
    $argLine = '-addr "{0}" -data "{1}"' -f $Listen, $data
    $proc = Start-Process -FilePath $exe -ArgumentList $argLine -WorkingDirectory $root -WindowStyle Hidden -PassThru -RedirectStandardOutput $outLog -RedirectStandardError $errLog
    Set-Content -Path $pidFile -Value $proc.Id -Encoding ASCII
    Start-Sleep -Milliseconds 900
    $alive = Get-Process -Id $proc.Id -ErrorAction SilentlyContinue
    if (-not $alive) {
        $detail = ''
        if (Test-Path $errLog) { $detail = (Get-Content $errLog -Tail 5 -ErrorAction SilentlyContinue) -join ' | ' }
        if (Test-Path $pidFile) { Remove-Item $pidFile -Force -ErrorAction SilentlyContinue }
        Write-AigateLog ('ERROR: AIGate failed to start. {0}' -f $detail)
        exit 1
    }
    if (Test-AigateHealth $Listen) {
        $dashboard = (Get-AigateHealthUrl $Listen) -replace '/healthz$', ''
        Write-AigateLog ('AIGate started in background (PID={0}) on {1}. Dashboard: {2}' -f $proc.Id, $Listen, $dashboard)
    } else {
        Write-AigateLog ('AIGate process started (PID={0}) but health check is not ready yet on {1}. Check logs\aigate.err.log.' -f $proc.Id, $Listen)
    }
}

function Show-AigateStatus {
    $pids = @(Get-AigatePids)
    $health = Test-AigateHealth $Listen
    if ($pids.Count -gt 0) {
        Write-AigateLog ('AIGate running (PID={0}); health={1}' -f ($pids -join ','), $health)
    } else {
        Write-AigateLog ('AIGate not running; health={0}' -f $health)
    }
}

Initialize-AigateDirs
switch ($Action) {
    'start' { Start-Aigate }
    'stop' { Stop-Aigate }
    'restart' {
        Stop-Aigate
        Start-Sleep -Milliseconds 300
        Start-Aigate
    }
    'status' { Show-AigateStatus }
}
