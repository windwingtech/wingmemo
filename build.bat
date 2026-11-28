@echo off
setlocal
cd /d "%~dp0"

echo ========================================
echo  WingMemo - build wingmemo.exe
echo ========================================

echo.
echo [1/2] Generate Windows resource (.syso): icon + manifest + version info...
pushd build
wails3 generate syso -arch amd64 -icon windows/icon.ico -manifest windows/wails.exe.manifest -info windows/info.json -out ../wails_windows_amd64.syso
if errorlevel 1 (
    popd
    echo [ERROR] wails3 generate syso failed.
    exit /b 1
)
popd

echo.
echo [2/2] Build wingmemo.exe (GUI subsystem, stripped with -s -w)...
go build -ldflags="-s -w -H windowsgui" -o wingmemo.exe .
if errorlevel 1 (
    echo [ERROR] go build failed.
    exit /b 1
)

echo.
echo ========================================
echo  [OK] Done: %~dp0wingmemo.exe
echo ========================================
for %%I in ("%~dp0wingmemo.exe") do echo  Size: %%~zI bytes
endlocal
