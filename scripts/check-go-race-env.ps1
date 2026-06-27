param(
    [string[]]$Packages = @("./internal/agent", "./internal/app"),
    [switch]$Run,
    [switch]$Json,
    [string]$OutputPath = ".alaric/race/latest.json"
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

function Get-RelativeRepoPath {
    param([string]$Path)

    $rootUri = [System.Uri](([System.IO.Path]::GetFullPath($repoRoot).TrimEnd('\', '/') + [System.IO.Path]::DirectorySeparatorChar))
    $targetUri = [System.Uri]([System.IO.Path]::GetFullPath($Path))
    return [System.Uri]::UnescapeDataString($rootUri.MakeRelativeUri($targetUri).ToString()).Replace("\", "/")
}

function ConvertTo-SafeText {
    param([string]$Text)

    if ([string]::IsNullOrWhiteSpace($Text)) {
        return ""
    }
    $safe = $Text
    $safe = $safe -replace '(?i)(api[_-]?key|token|bearer|password|secret)\s*[:=]\s*[^,\s;''"]+', '$1=[redacted]'
    $safe = $safe -replace '(?i)bearer\s+[a-z0-9._~+/=-]+', 'Bearer [redacted]'
    $safe = $safe -replace '(?i)sk-[a-z0-9][a-z0-9_-]{7,}', 'sk-[redacted]'
    $safe = $safe -replace '(?i)github_pat_[a-z0-9_]{8,}', 'github_pat_[redacted]'
    $safe = $safe -replace '(?i)gh[pousr]_[a-z0-9_]{8,}', 'gh[redacted]'
    $safe = $safe -replace '(?i)ya29\.[a-z0-9._-]+', 'ya29.[redacted]'
    $safe = $safe -replace '(?i)xox[baprs]-[a-z0-9-]+', 'xox[redacted]'
    if ($safe.Length -gt 240) {
        return $safe.Substring(0, 240) + "..."
    }
    return $safe
}

function Get-ObjectPropertyValue {
    param(
        [object]$Object,
        [string]$Name,
        [object]$DefaultValue = $null
    )

    if ($null -eq $Object) {
        return $DefaultValue
    }
    if ($Object -is [System.Collections.IDictionary] -and $Object.Contains($Name)) {
        $value = $Object[$Name]
        if ($null -ne $value) {
            return $value
        }
        return $DefaultValue
    }
    $property = $Object.PSObject.Properties[$Name]
    if ($null -eq $property -or $null -eq $property.Value) {
        return $DefaultValue
    }
    return $property.Value
}

function Test-PathInsideRepo {
    param([string]$Path)

    $root = [System.IO.Path]::GetFullPath($repoRoot).TrimEnd('\', '/')
    $target = [System.IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    return $target.Equals($root, [System.StringComparison]::OrdinalIgnoreCase) -or
        $target.StartsWith($root + [System.IO.Path]::DirectorySeparatorChar, [System.StringComparison]::OrdinalIgnoreCase)
}

function Assert-SafeReportPath {
    param([string]$Path)

    if (-not (Test-PathInsideRepo $Path)) {
        return
    }

    $relative = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relative
    if ($LASTEXITCODE -ne 0) {
        throw "OutputPath inside repository must be ignored by git: $(ConvertTo-SafeText $relative)"
    }
}

function Resolve-ReportOutputPath {
    if ([string]::IsNullOrWhiteSpace($OutputPath)) {
        return ""
    }
    if ([System.IO.Path]::IsPathRooted($OutputPath)) {
        return [System.IO.Path]::GetFullPath($OutputPath)
    }
    return [System.IO.Path]::GetFullPath((Join-Path $repoRoot $OutputPath))
}

function Test-IgnoredRepoReportPath {
    param([string]$Path)

    if ([string]::IsNullOrWhiteSpace($Path) -or -not (Test-PathInsideRepo $Path)) {
        return $false
    }

    $relative = Get-RelativeRepoPath $Path
    git check-ignore -q -- $relative
    return ($LASTEXITCODE -eq 0)
}

function Read-ExistingRaceReport {
    $target = Resolve-ReportOutputPath
    if ([string]::IsNullOrWhiteSpace($target) -or -not (Test-IgnoredRepoReportPath $target) -or -not (Test-Path $target -PathType Leaf)) {
        return $null
    }

    try {
        $jsonText = [System.IO.File]::ReadAllText($target, [System.Text.Encoding]::UTF8)
        return $jsonText | ConvertFrom-Json
    } catch {
        return $null
    }
}

function ConvertTo-GB {
    param([double]$Bytes)

    if ($Bytes -le 0) {
        return 0
    }
    return [math]::Round($Bytes / 1GB, 2)
}

function Get-DriveFreeGB {
    param([string]$Root)

    if ([string]::IsNullOrWhiteSpace($Root)) {
        return 0
    }
    $normalizedRoot = [System.IO.Path]::GetFullPath($Root).TrimEnd('\')
    $drive = @(Get-PSDrive -PSProvider FileSystem | Where-Object {
            -not [string]::IsNullOrWhiteSpace([string]$_.Root) -and
            [System.IO.Path]::GetFullPath([string]$_.Root).TrimEnd('\') -ieq $normalizedRoot
        } | Select-Object -First 1)
    if ($drive.Count -eq 0 -or $null -eq $drive[0].Free) {
        return 0
    }
    return ConvertTo-GB ([double]$drive[0].Free)
}

function New-InstallFootprint {
    [pscustomobject][ordered]@{
        toolchain                    = "MSYS2 mingw-w64 gcc"
        estimated_installed_gb       = "1.5-3"
        recommended_free_gb          = 6
        includes_package_cache_space = $true
        note                         = "Actual size varies by selected MSYS2 environment and package cache; keep extra space on TEMP and install drives."
    }
}

function New-EmptyLastRaceRun {
    param([string]$SafeCommand)

    [pscustomobject][ordered]@{
        exists             = $false
        executed           = $false
        status             = "unknown"
        exit_code          = $null
        duration_ms        = 0
        packages           = @($Packages | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        command            = $SafeCommand
        stores_full_output = $false
        recorded_at        = ""
    }
}

function ConvertTo-LastRaceRun {
    param(
        [object]$RaceRun,
        [string]$FallbackRecordedAt = "",
        [switch]$RequireExecuted
    )

    if ($null -eq $RaceRun) {
        return $null
    }

    $executed = [bool](Get-ObjectPropertyValue $RaceRun "executed" $false)
    if ($RequireExecuted -and -not $executed) {
        return $null
    }

    $exitCode = $null
    $rawExitCode = Get-ObjectPropertyValue $RaceRun "exit_code" $null
    if ($null -ne $rawExitCode) {
        $exitCode = [int]$rawExitCode
    }

    $recordedAt = [string](Get-ObjectPropertyValue $RaceRun "recorded_at" "")
    if ([string]::IsNullOrWhiteSpace($recordedAt)) {
        $recordedAt = $FallbackRecordedAt
    }

    [pscustomobject][ordered]@{
        exists             = $true
        executed           = $executed
        status             = ConvertTo-SafeText ([string](Get-ObjectPropertyValue $RaceRun "status" "unknown"))
        exit_code          = $exitCode
        duration_ms        = [int64](Get-ObjectPropertyValue $RaceRun "duration_ms" 0)
        packages           = @(@(Get-ObjectPropertyValue $RaceRun "packages" @()) | Select-Object -First 8 | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        command            = ConvertTo-SafeText ([string](Get-ObjectPropertyValue $RaceRun "command" ""))
        stores_full_output = [bool](Get-ObjectPropertyValue $RaceRun "stores_full_output" $false)
        recorded_at        = ConvertTo-SafeText $recordedAt
    }
}

function Get-PreviousLastRaceRun {
    param([object]$Report)

    if ($null -eq $Report) {
        return $null
    }

    $lastRaceRun = ConvertTo-LastRaceRun (Get-ObjectPropertyValue $Report "last_race_run" $null) ([string](Get-ObjectPropertyValue $Report "generated_at" "")) -RequireExecuted
    if ($null -ne $lastRaceRun) {
        return $lastRaceRun
    }

    return ConvertTo-LastRaceRun (Get-ObjectPropertyValue $Report "race_run" $null) ([string](Get-ObjectPropertyValue $Report "generated_at" "")) -RequireExecuted
}

function Get-DiskSpaceReport {
    $footprint = New-InstallFootprint
    $repoRootDrive = [System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath($repoRoot))
    $tempRootDrive = [System.IO.Path]::GetPathRoot([System.IO.Path]::GetFullPath([System.IO.Path]::GetTempPath()))
    $repoFreeGB = Get-DriveFreeGB $repoRootDrive
    $tempFreeGB = Get-DriveFreeGB $tempRootDrive
    $recommendedFreeGB = [double]$footprint.recommended_free_gb

    $driveItems = @()
    foreach ($drive in @(Get-PSDrive -PSProvider FileSystem | Where-Object { -not [string]::IsNullOrWhiteSpace([string]$_.Root) })) {
        $driveItems += [pscustomobject][ordered]@{
            root    = ConvertTo-SafeText ([string]$drive.Root)
            free_gb = ConvertTo-GB ([double]$drive.Free)
        }
    }

    [pscustomobject][ordered]@{
        repo_drive_root               = ConvertTo-SafeText $repoRootDrive
        repo_free_gb                  = $repoFreeGB
        temp_drive_root               = ConvertTo-SafeText $tempRootDrive
        temp_free_gb                  = $tempFreeGB
        recommended_toolchain_free_gb = $recommendedFreeGB
        enough_for_toolchain_install  = ($repoFreeGB -ge $recommendedFreeGB -and $tempFreeGB -ge $recommendedFreeGB)
        drives                        = @($driveItems | Sort-Object root)
    }
}

function New-RaceReport {
    param(
        [string]$Status,
        [string]$Reason,
        [string[]]$Hints = @(),
        [object[]]$NextActions = @(),
        [string]$GoOS = "",
        [string]$GoArch = "",
        [string]$CgoEnabled = "",
        [string]$CC = "",
        [string]$CompilerCommand = "",
        [bool]$CompilerAvailable = $false,
        [object]$DiskSpace = $null,
        [object]$InstallFootprint = $null,
        [object]$RaceRun = $null,
        [object]$LastRaceRun = $null
    )

    $generatedAt = Get-Date -Format "o"
    $safeCommand = ConvertTo-SafeText ("go test -count=1 -race " + ($Packages -join " "))
    if ($null -eq $RaceRun) {
        $RaceRun = [pscustomobject][ordered]@{
            executed           = $false
            status             = "not_run"
            exit_code          = $null
            duration_ms        = 0
            packages           = @($Packages | ForEach-Object { ConvertTo-SafeText ([string]$_) })
            command            = $safeCommand
            stores_full_output = $false
            recorded_at        = $generatedAt
        }
    }
    if ([bool](Get-ObjectPropertyValue $RaceRun "executed" $false)) {
        $LastRaceRun = ConvertTo-LastRaceRun $RaceRun $generatedAt -RequireExecuted
    } elseif ($null -eq $LastRaceRun) {
        $LastRaceRun = New-EmptyLastRaceRun $safeCommand
    }

    [pscustomobject][ordered]@{
        schema_version   = 1
        generated_at     = $generatedAt
        status           = ConvertTo-SafeText $Status
        reason           = ConvertTo-SafeText $Reason
        hints            = @($Hints | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        next_actions     = @($NextActions | Select-Object -First 6 | ForEach-Object {
                [pscustomobject][ordered]@{
                    id       = ConvertTo-SafeText ([string]$_.id)
                    priority = ConvertTo-SafeText ([string]$_.priority)
                    reason   = ConvertTo-SafeText ([string]$_.reason)
                    command  = ConvertTo-SafeText ([string]$_.command)
                }
            })
        go               = [pscustomobject][ordered]@{
            goos             = ConvertTo-SafeText $GoOS
            goarch           = ConvertTo-SafeText $GoArch
            cgo_enabled      = ConvertTo-SafeText $CgoEnabled
            cc               = ConvertTo-SafeText $CC
            compiler_command = ConvertTo-SafeText $CompilerCommand
            compiler_available = $CompilerAvailable
        }
        disk_space       = $DiskSpace
        install_footprint = $InstallFootprint
        packages         = @($Packages | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        command          = $safeCommand
        race_run         = $RaceRun
        last_race_run    = $LastRaceRun
        sensitive_policy = [pscustomobject][ordered]@{
            stores_secret_value = $false
            stores_full_output  = $false
            stores_full_paths    = $false
            output_git_ignored  = $true
        }
    }
}

function Write-RaceReport {
    param([object]$Report)

    $jsonText = $Report | ConvertTo-Json -Depth 6
    if (-not [string]::IsNullOrWhiteSpace($OutputPath)) {
        $target = Resolve-ReportOutputPath
        Assert-SafeReportPath $target
        $targetDir = Split-Path -Parent $target
        if (-not [string]::IsNullOrWhiteSpace($targetDir)) {
            New-Item -ItemType Directory -Force -Path $targetDir | Out-Null
        }
        $jsonText | Set-Content -LiteralPath $target -Encoding UTF8
    }

    if ($Json) {
        $jsonText
        return
    }

    if ($Report.status -eq "pass") {
        Write-Host ("race-env:ready GOOS=" + $Report.go.goos + " GOARCH=" + $Report.go.goarch + " CGO_ENABLED=" + $Report.go.cgo_enabled + " CC=" + $Report.go.cc)
        Write-Host ("race-env:command " + $Report.command)
        if ($null -ne $Report.race_run -and [bool]$Report.race_run.executed) {
            Write-Host ("race-env:run status=" + $Report.race_run.status + " exit_code=" + $Report.race_run.exit_code + " duration_ms=" + $Report.race_run.duration_ms)
        }
        foreach ($hint in @($Report.hints)) {
            Write-Host ("race-env:hint " + $hint)
        }
        if ($null -ne $Report.disk_space) {
            Write-Host ("race-env:disk repo_drive=" + $Report.disk_space.repo_drive_root + " repo_free_gb=" + $Report.disk_space.repo_free_gb + " temp_drive=" + $Report.disk_space.temp_drive_root + " temp_free_gb=" + $Report.disk_space.temp_free_gb + " recommended_free_gb=" + $Report.disk_space.recommended_toolchain_free_gb + " enough_for_toolchain_install=" + $Report.disk_space.enough_for_toolchain_install)
        }
        return
    }

    Write-Host ("race-env:" + $Report.status + " " + $Report.reason)
    foreach ($hint in @($Report.hints)) {
        Write-Host ("race-env:hint " + $hint)
    }
    if ($null -ne $Report.disk_space) {
        Write-Host ("race-env:disk repo_drive=" + $Report.disk_space.repo_drive_root + " repo_free_gb=" + $Report.disk_space.repo_free_gb + " temp_drive=" + $Report.disk_space.temp_drive_root + " temp_free_gb=" + $Report.disk_space.temp_free_gb + " recommended_free_gb=" + $Report.disk_space.recommended_toolchain_free_gb + " enough_for_toolchain_install=" + $Report.disk_space.enough_for_toolchain_install)
    }
    foreach ($action in @($Report.next_actions)) {
        Write-Host ("race-env:action " + $action.id + " -> " + $action.command)
    }
    if ($null -ne $Report.race_run -and [bool]$Report.race_run.executed) {
        Write-Host ("race-env:run status=" + $Report.race_run.status + " exit_code=" + $Report.race_run.exit_code + " duration_ms=" + $Report.race_run.duration_ms)
    }
}

$previousLastRaceRun = Get-PreviousLastRaceRun (Read-ExistingRaceReport)

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $report = New-RaceReport -Status "skipped" -Reason "go is not available on PATH" -LastRaceRun $previousLastRaceRun
    Write-RaceReport $report
    exit 0
}

$goos = (& go env GOOS).Trim()
$goarch = (& go env GOARCH).Trim()
$cgoEnabled = (& go env CGO_ENABLED).Trim()
$cc = (& go env CC).Trim()

$compilerCommand = $cc
if ($compilerCommand -match "\s") {
    $compilerCommand = ($compilerCommand -split "\s+")[0]
}
if ([string]::IsNullOrWhiteSpace($compilerCommand)) {
    $compilerCommand = "gcc"
}

$compilerAvailable = [bool](Get-Command $compilerCommand -ErrorAction SilentlyContinue)
$installFootprint = New-InstallFootprint
$diskSpace = Get-DiskSpaceReport
$commonGccPaths = @(
    @(
        "D:\msys64\ucrt64\bin\gcc.exe",
        "D:\msys64\mingw64\bin\gcc.exe",
        "C:\msys64\mingw64\bin\gcc.exe",
        "C:\msys64\ucrt64\bin\gcc.exe"
    ) | Where-Object { Test-Path $_ }
)
$detectedGccPath = ""
if (-not $compilerAvailable -and $commonGccPaths.Count -gt 0 -and $compilerCommand -match '^(gcc|cc)$') {
    $detectedGccPath = [string]$commonGccPaths[0]
    $detectedGccBin = Split-Path -Parent $detectedGccPath
    if (($env:PATH -split ';' | Where-Object { $_.TrimEnd('\') -ieq $detectedGccBin.TrimEnd('\') }).Count -eq 0) {
        $env:PATH = $detectedGccBin + ";" + $env:PATH
    }
    $compilerAvailable = [bool](Get-Command $compilerCommand -ErrorAction SilentlyContinue)
}
$missingReasons = @()
$hints = @()
$nextActions = @()
if (-not [string]::IsNullOrWhiteSpace($detectedGccPath)) {
    $hints += ("Using detected gcc candidate for this check: " + $detectedGccPath)
}

if ($cgoEnabled -ne "1") {
    $missingReasons += ("CGO_ENABLED=" + $cgoEnabled)
    $hints += "PowerShell: `$env:CGO_ENABLED = '1'"
    $hints += "After the run: Remove-Item Env:\CGO_ENABLED -ErrorAction SilentlyContinue"
    $nextActions += [pscustomobject][ordered]@{
        id       = "enable-cgo"
        priority = "high"
        reason   = "Go race detector requires CGO_ENABLED=1 on Windows."
        command  = "`$env:CGO_ENABLED = '1'"
    }
}

if (-not $compilerAvailable) {
    $missingReasons += ("C compiler '" + $compilerCommand + "' is not available on PATH")
    if ($commonGccPaths.Count -gt 0) {
        $gccPath = [string]$commonGccPaths[0]
        $hints += ("Detected gcc candidate: " + $gccPath)
        $hints += ("PowerShell: `$env:PATH = '" + (Split-Path -Parent $gccPath) + ";' + `$env:PATH")
        $nextActions += [pscustomobject][ordered]@{
            id       = "prepend-gcc-path"
            priority = "high"
            reason   = "A local gcc candidate exists but is not on PATH."
            command  = "`$env:PATH = '" + (Split-Path -Parent $gccPath) + ";' + `$env:PATH"
        }
    } else {
        $hints += "Install a Windows gcc toolchain such as MSYS2 mingw-w64, then add its bin directory to PATH."
        $hints += "MSYS2 mingw-w64 gcc usually needs about $($installFootprint.estimated_installed_gb) GB installed plus package cache space; keep at least $($installFootprint.recommended_free_gb) GB free on the install and TEMP drives before installing."
        if (-not [bool]$diskSpace.enough_for_toolchain_install) {
            $hints += "Current disk space is tight for toolchain installation: repo drive $($diskSpace.repo_drive_root) has $($diskSpace.repo_free_gb) GB free; TEMP drive $($diskSpace.temp_drive_root) has $($diskSpace.temp_free_gb) GB free."
            $nextActions += [pscustomobject][ordered]@{
                id       = "free-disk-for-gcc"
                priority = "high"
                reason   = "TEMP or install drive free space is below the recommended local toolchain installation buffer."
                command  = "Get-PSDrive -PSProvider FileSystem"
            }
        }
        $hints += "Common PATH entries: C:\msys64\mingw64\bin or C:\msys64\ucrt64\bin"
        $nextActions += [pscustomobject][ordered]@{
            id       = "install-gcc-toolchain"
            priority = "medium"
            reason   = "No local gcc candidate was found on common MSYS2 paths; check disk space before installing."
            command  = "Install MSYS2 mingw-w64 locally, then add C:\msys64\ucrt64\bin or C:\msys64\mingw64\bin to PATH."
        }
    }
}

if ($missingReasons.Count -gt 0) {
    $hints += "When both requirements are ready: powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Run"
    $nextActions += [pscustomobject][ordered]@{
        id       = "rerun-race-check"
        priority = "medium"
        reason   = "Recheck and run race tests after cgo and compiler requirements are ready."
        command  = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Run"
    }
    $report = New-RaceReport `
        -Status "skipped" `
        -Reason (($missingReasons -join "; ") + "; Go race detector requires cgo and a C compiler on Windows") `
        -Hints $hints `
        -NextActions $nextActions `
        -GoOS $goos `
        -GoArch $goarch `
        -CgoEnabled $cgoEnabled `
        -CC $cc `
        -CompilerCommand $compilerCommand `
        -CompilerAvailable $compilerAvailable `
        -DiskSpace $diskSpace `
        -InstallFootprint $installFootprint `
        -LastRaceRun $previousLastRaceRun
    Write-RaceReport $report
    exit 0
}

if ($Run) {
    $raceWatch = [System.Diagnostics.Stopwatch]::StartNew()
    & go test -count=1 -race @Packages
    $raceExitCode = $LASTEXITCODE
    $raceWatch.Stop()
    $raceStatus = if ($raceExitCode -eq 0) { "pass" } else { "block" }
    $raceRun = [pscustomobject][ordered]@{
        executed           = $true
        status             = $raceStatus
        exit_code          = [int]$raceExitCode
        duration_ms        = [int64]$raceWatch.ElapsedMilliseconds
        packages           = @($Packages | ForEach-Object { ConvertTo-SafeText ([string]$_) })
        command            = ConvertTo-SafeText ("go test -count=1 -race " + ($Packages -join " "))
        stores_full_output = $false
        recorded_at        = Get-Date -Format "o"
    }
    $reportStatus = if ($raceExitCode -eq 0) { "pass" } else { "block" }
    $reportReason = if ($raceExitCode -eq 0) { "Go race detector environment is ready; race tests passed" } else { "go test -race failed" }
    $raceNextActions = @()
    if ($raceExitCode -ne 0) {
        $raceNextActions += [pscustomobject][ordered]@{
            id       = "rerun-race-tests"
            priority = "high"
            reason   = "Race tests failed; inspect console output and rerun after fixing the failing package."
            command  = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Run"
        }
    }
    $report = New-RaceReport `
        -Status $reportStatus `
        -Reason $reportReason `
        -Hints $hints `
        -NextActions $raceNextActions `
        -GoOS $goos `
        -GoArch $goarch `
        -CgoEnabled $cgoEnabled `
        -CC $cc `
        -CompilerCommand $compilerCommand `
        -CompilerAvailable $compilerAvailable `
        -DiskSpace $diskSpace `
        -InstallFootprint $installFootprint `
        -RaceRun $raceRun
    Write-RaceReport $report
    exit $raceExitCode
}

$report = New-RaceReport `
    -Status "pass" `
    -Reason "Go race detector environment is ready" `
    -Hints $hints `
    -NextActions @([pscustomobject][ordered]@{
            id       = "run-race-tests"
            priority = "medium"
            reason   = "Race detector environment is ready."
            command  = "powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Run"
        }) `
    -GoOS $goos `
    -GoArch $goarch `
    -CgoEnabled $cgoEnabled `
    -CC $cc `
    -CompilerCommand $compilerCommand `
    -CompilerAvailable $compilerAvailable `
    -DiskSpace $diskSpace `
    -InstallFootprint $installFootprint `
    -LastRaceRun $previousLastRaceRun
Write-RaceReport $report
