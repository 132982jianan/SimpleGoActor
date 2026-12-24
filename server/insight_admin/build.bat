@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

set "NO_PAUSE="
if /i "%~1"=="--no-pause" set "NO_PAUSE=1"

set "ADMIN_DIR=%~dp0"
if "%ADMIN_DIR:~-1%"=="\" set "ADMIN_DIR=%ADMIN_DIR:~0,-1%"
for %%I in ("%ADMIN_DIR%\..\..") do set "ROOT_DIR=%%~fI"
set "TARGET_DIST=%ROOT_DIR%\deploy\data\insight\admin_dist"

set "EXIT_CODE=0"

echo ==================================================
echo [1/2] 构建 Insight 运维后台前端 (Vue 3 + Element Plus)...
echo ==================================================
where npm >nul 2>&1
if not errorlevel 1 (
    pushd "%ADMIN_DIR%"
    if not exist "node_modules" (
        echo 首次构建，正在安装前端依赖...
        call npm install
        if errorlevel 1 (
            popd
            echo [错误] npm install 失败！
            set "EXIT_CODE=1"
            goto :finish
        )
    )
    call npm run build
    if errorlevel 1 (
        popd
        echo [错误] npm run build 失败！
        set "EXIT_CODE=1"
        goto :finish
    )
    popd
) else (
    echo 未检测到宿主机 npm，使用 Docker node:22-alpine 容器构建...
    docker run --rm ^
        -v "%ADMIN_DIR%:/workspace" ^
        -w /workspace ^
        swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/node:22-alpine ^
        sh -c "set -e; [ -d node_modules ] || npm install; npm run build"
    if errorlevel 1 (
        echo [错误] Docker 前端构建失败！
        set "EXIT_CODE=1"
        goto :finish
    )
)

echo ==================================================
echo [2/2] 同步静态产物至 deploy\data\insight\admin_dist...
echo ==================================================
if exist "%TARGET_DIST%" rmdir /S /Q "%TARGET_DIST%"
mkdir "%TARGET_DIST%"
xcopy /E /I /Y /Q "%ADMIN_DIR%\dist\*" "%TARGET_DIST%\" >nul
if errorlevel 1 (
    echo [错误] 同步前端静态产物失败！
    set "EXIT_CODE=1"
    goto :finish
)

echo ==================================================
echo Insight 前端静态产物构建并同步完成（刷新浏览器即生效）！
echo ==================================================

:finish
echo.
if not defined NO_PAUSE pause
endlocal & exit /b %EXIT_CODE%
