param(
    [string]$Addr = "127.0.0.1:9876",
    [switch]$Build,
    [switch]$Open,
    [switch]$CheckOnly
)

$ErrorActionPreference = "Stop"

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot = Resolve-Path (Join-Path $scriptDir "..")
$binary = Join-Path $repoRoot "alaric.exe"

function Write-Step {
    param([string]$Message)
    Write-Host "[dev-web] $Message"
}

function Test-CommandAvailable {
    param([string]$Name)
    return $null -ne (Get-Command $Name -ErrorAction SilentlyContinue)
}

function Test-TcpPortInUse {
    param([string]$HostName, [int]$Port)
    $client = [System.Net.Sockets.TcpClient]::new()
    try {
        $iar = $client.BeginConnect($HostName, $Port, $null, $null)
        if (-not $iar.AsyncWaitHandle.WaitOne(300)) {
            return $false
        }
        $client.EndConnect($iar)
        return $true
    } catch {
        return $false
    } finally {
        $client.Close()
    }
}

function Test-GitIgnored {
    param([string]$RelativePath)

    Push-Location $repoRoot
    try {
        git check-ignore -q -- $RelativePath
        return $LASTEXITCODE -eq 0
    } finally {
        Pop-Location
    }
}

function Test-DirectoryWritable {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path)) {
        return $false
    }

    try {
        if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
            New-Item -ItemType Directory -Path $Path -Force | Out-Null
        }
        $probePath = Join-Path $Path ("alaric-write-probe-{0}.tmp" -f ([guid]::NewGuid().ToString("N")))
        Set-Content -LiteralPath $probePath -Value "probe" -Encoding ASCII
        Remove-Item -LiteralPath $probePath -Force
        return $true
    } catch {
        return $false
    }
}

function Resolve-GoBuildTempDir {
    if (Test-DirectoryWritable $env:GOTMPDIR) {
        return $env:GOTMPDIR
    }

    foreach ($candidate in @($env:TMP, $env:TEMP, [System.IO.Path]::GetTempPath())) {
        if (Test-DirectoryWritable $candidate) {
            return ""
        }
    }

    $fallbackRelative = ".alaric/tmp/go-build"
    $fallback = Join-Path $repoRoot $fallbackRelative
    if (-not (Test-GitIgnored $fallbackRelative)) {
        throw "fallback Go temp directory must be ignored by git: $fallbackRelative"
    }
    if (-not (Test-DirectoryWritable $fallback)) {
        throw "no writable Go build temp directory found"
    }
    return $fallback
}

if ($Addr -notmatch "^(.+):(\d+)$") {
    throw "Addr must be in host:port format, got: $Addr"
}

$hostName = $Matches[1]
$port = [int]$Matches[2]
$url = "http://$Addr"

Write-Step "repo: $repoRoot"
Write-Step "addr: $Addr"

$binaryExistedBefore = Test-Path $binary
$builtBinaryThisRun = $false

if (Test-TcpPortInUse -HostName $hostName -Port $port) {
    Write-Host "Port $Addr is already in use." -ForegroundColor Yellow
    Write-Host "Try: .\scripts\dev-web.ps1 -Addr 127.0.0.1:19991"
    exit 1
}

if ($Build -or -not (Test-Path $binary)) {
    if (-not (Test-CommandAvailable "go")) {
        throw "go is required to build alaric.exe"
    }
    Write-Step "building alaric.exe"
    Push-Location $repoRoot
    $previousGoTmpDir = $env:GOTMPDIR
    try {
        $goTmpDir = Resolve-GoBuildTempDir
        if (-not [string]::IsNullOrWhiteSpace($goTmpDir)) {
            $env:GOTMPDIR = $goTmpDir
            Write-Step "go temp: $goTmpDir"
        }
        go build -o alaric.exe ./cmd/alaric
    } finally {
        $env:GOTMPDIR = $previousGoTmpDir
        Pop-Location
    }
    $builtBinaryThisRun = $true
}

if (-not (Test-Path $binary)) {
    throw "alaric.exe was not found or built"
}

Write-Step "binary: $binary"
Write-Step "web url: $url"
Write-Step "config: .alaric.toml / .z9.toml or provider environment variables"

if ($CheckOnly) {
    if ($builtBinaryThisRun -and -not $binaryExistedBefore -and (Test-GitIgnored "alaric.exe")) {
        Remove-Item -LiteralPath $binary -Force
        Write-Step "removed check-only binary: $binary"
    }
    Write-Step "check only complete"
    exit 0
}

$env:ALARIC_WEB_ADDR = $Addr
if ($Open) {
    Start-Process $url
}

Write-Step "starting web server, press Ctrl+C to stop"
Push-Location $repoRoot
try {
    & $binary --web
} finally {
    Pop-Location
}
