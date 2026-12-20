@echo off
chcp 65001 >nul
setlocal

set "NO_PAUSE="
if /i "%~1"=="--no-pause" set "NO_PAUSE=1"

set "DEPLOY_DIR=%~dp0"
if "%DEPLOY_DIR:~-1%"=="\" set "DEPLOY_DIR=%DEPLOY_DIR:~0,-1%"

pushd "%DEPLOY_DIR%"

echo ==================================================
echo [1/4] 优雅停止入口服 portal...
echo ==================================================
docker compose stop -t 20 portal

echo ==================================================
echo [2/4] 优雅停止逻辑服 game1 / game2（等待玩家刷盘并释放账号占位）...
echo ==================================================
docker compose stop -t 25 game1 game2

echo ==================================================
echo [3/4] 优雅停止对局服 room1 / room2 与中心服 center...
echo ==================================================
docker compose stop -t 20 room1 room2 center

echo ==================================================
echo [4/4] 停止基础设施 mongodb 与 etcd 并清理容器...
echo ==================================================
docker compose down

popd
echo ==================================================
echo SimpleGoActor 集群已按依赖逆序优雅停止！
echo ==================================================
echo.
if not defined NO_PAUSE pause
endlocal
