@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

set "NO_PAUSE="
if /i "%~1"=="--no-pause" set "NO_PAUSE=1"

set "DEPLOY_DIR=%~dp0"
if "%DEPLOY_DIR:~-1%"=="\" set "DEPLOY_DIR=%DEPLOY_DIR:~0,-1%"
for %%I in ("%DEPLOY_DIR%\..") do set "ROOT_DIR=%%~fI"

if not exist "%DEPLOY_DIR%\.env" (
    echo 未检测到 deploy\.env，自动从 .env.example 复制...
    copy /Y "%DEPLOY_DIR%\.env.example" "%DEPLOY_DIR%\.env" >nul
)

set "GO_BUILDER_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/golang:1.24-alpine"
for /f "usebackq tokens=1,* delims==" %%A in ("%DEPLOY_DIR%\.env") do (
    if /i "%%A"=="GO_BUILDER_IMAGE" set "GO_BUILDER_IMAGE=%%B"
)

if not exist "%DEPLOY_DIR%\data\go-cache\pkg\mod" mkdir "%DEPLOY_DIR%\data\go-cache\pkg\mod"
if not exist "%DEPLOY_DIR%\data\go-cache\go-build" mkdir "%DEPLOY_DIR%\data\go-cache\go-build"
if not exist "%DEPLOY_DIR%\data\gameserver\bin" mkdir "%DEPLOY_DIR%\data\gameserver\bin"
if not exist "%DEPLOY_DIR%\data\gameserver\config\json" mkdir "%DEPLOY_DIR%\data\gameserver\config\json"
if not exist "%DEPLOY_DIR%\data\etcd" mkdir "%DEPLOY_DIR%\data\etcd"
if not exist "%DEPLOY_DIR%\data\mongodb" mkdir "%DEPLOY_DIR%\data\mongodb"

set "EXIT_CODE=0"

echo ==================================================
echo [1/3] Docker 容器内运行 Go 单元测试与静态交叉编译...
echo ==================================================
docker run --rm ^
    -e GOPROXY=https://goproxy.cn,direct ^
    -e GOTOOLCHAIN=auto ^
    -e GOMODCACHE=/go-cache/pkg/mod ^
    -e GOCACHE=/go-cache/go-build ^
    -v "%ROOT_DIR%:/workspace" ^
    -v "%DEPLOY_DIR%\data\go-cache:/go-cache" ^
    -w /workspace/server ^
    %GO_BUILDER_IMAGE% sh -c "set -e; go vet ./...; go test -v ./...; CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o /workspace/deploy/data/gameserver/bin/gameserver ./server"

if errorlevel 1 (
    echo [错误] Go 测试或编译失败，已终止启动！
    set "EXIT_CODE=1"
    goto :finish
)

copy /Y "%ROOT_DIR%\server\config\default.yaml" "%DEPLOY_DIR%\data\gameserver\config\default.yaml" >nul
del /Q "%DEPLOY_DIR%\data\gameserver\config\json\*.json" 2>nul
copy /Y "%ROOT_DIR%\server\config\json\*.json" "%DEPLOY_DIR%\data\gameserver\config\json\" >nul

echo ==================================================
echo [2/3] 启动基础设施容器（etcd + mongodb）并等待就绪...
echo ==================================================
pushd "%DEPLOY_DIR%"
docker compose up -d --wait etcd mongodb
if errorlevel 1 (
    popd
    echo [错误] etcd 或 mongodb 启动失败！
    set "EXIT_CODE=1"
    goto :finish
)

echo ==================================================
echo [3/3] 按依赖顺序启动 14 容器 SLG 集群（center / alliance1~4 / game1~5 + game1001 / portal）...
echo ==================================================
docker compose up -d --force-recreate --remove-orphans center alliance1 alliance2 alliance3 alliance4 game1 game2 game3 game4 game5 game1001 portal
if errorlevel 1 (
    popd
    echo [错误] 业务节点启动失败！
    set "EXIT_CODE=1"
    goto :finish
)

docker compose ps
popd

echo ==================================================
echo SimpleGoActor 一服一进程 SLG 14 容器集群启动完成（5常规服 + 1KvK + 4联盟服）！
echo Portal 选服入口: http://127.0.0.1:30000/api/sectors?account=alice
echo 前端客户端启动 : cd client ^&^& npm install ^&^& npm run dev (http://127.0.0.1:5190)
echo ==================================================

:finish
echo.
if not defined NO_PAUSE pause
endlocal & exit /b %EXIT_CODE%