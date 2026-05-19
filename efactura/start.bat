@echo off
title E-Factura Server
echo ========================================
echo   E-Factura - Electronic Invoice Manager
echo ========================================
echo.

REM Create data directory if it doesn't exist
if not exist "%~dp0core\data" (
    echo Setting up E-Factura for first time...
    mkdir "%~dp0core\data"
    echo Setup complete!
    echo.
)

echo Starting server...
echo.

cd /d "%~dp0core"

start "" "http://127.0.0.1:3000"

efactura.exe

pause
