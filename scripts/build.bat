@echo off
echo ========================================
echo Alaric Build Script
echo ========================================

echo [1/3] Building frontend...
cd /d "%~dp0..\frontend"
call npm install --silent 2>nul
call npm run build
if %ERRORLEVEL% neq 0 (
    echo ERROR: Frontend build failed
    exit /b 1
)

echo [2/3] Copying frontend dist...
cd /d "%~dp0.."
if exist "internal\app\dist" rmdir /s /q "internal\app\dist"
xcopy /e /i /q "frontend\dist" "internal\app\dist"

echo [3/3] Building Go binary...
go build -o alaric.exe ./cmd/alaric

echo.
echo Build complete: alaric.exe
echo Run: alaric --web  (Web mode) or alaric --tui  (Terminal mode)
