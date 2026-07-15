@echo off
echo ========================================
echo Alaric Build Script
echo ========================================

echo [1/3] Building frontend...
cd /d "%~dp0..\frontend"
call npm ci
if %ERRORLEVEL% neq 0 (
    echo ERROR: Frontend dependency install failed
    exit /b 1
)
call npm run build:embed
if %ERRORLEVEL% neq 0 (
    echo ERROR: Frontend build failed
    exit /b 1
)

echo [2/3] Frontend dist synced for Go embed
cd /d "%~dp0.."

echo [3/3] Building Go binary...
go build -o alaric.exe ./cmd/alaric
if errorlevel 1 (
    echo ERROR: Go build failed
    exit /b 1
)

echo.
echo Build complete: alaric.exe
echo Run: alaric --web  (Web mode) or alaric --tui  (Terminal mode)
