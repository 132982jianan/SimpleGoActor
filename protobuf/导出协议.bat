@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

set "NO_PAUSE="
if /i "%~1"=="--no-pause" set "NO_PAUSE=1"

set "PROTO_DIR=%~dp0"
if "%PROTO_DIR:~-1%"=="\" set "PROTO_DIR=%PROTO_DIR:~0,-1%"
for %%I in ("%PROTO_DIR%\..") do set "ROOT_DIR=%%~fI"

set "GO_BUILDER_IMAGE=swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/golang:1.24-alpine"
if exist "%ROOT_DIR%\deploy\.env" (
    for /f "usebackq tokens=1,* delims==" %%A in ("%ROOT_DIR%\deploy\.env") do (
        if /i "%%A"=="GO_BUILDER_IMAGE" set "GO_BUILDER_IMAGE=%%B"
    )
)

set "EXIT_CODE=0"

echo ==================================================
echo [1/2] 使用 Docker 生成 Go Protobuf 代码...
echo ==================================================
if not exist "%ROOT_DIR%\deploy\data\go-cache\pkg\mod" mkdir "%ROOT_DIR%\deploy\data\go-cache\pkg\mod"
if not exist "%ROOT_DIR%\deploy\data\go-cache\go-build" mkdir "%ROOT_DIR%\deploy\data\go-cache\go-build"
if not exist "%ROOT_DIR%\deploy\data\go-cache\bin" mkdir "%ROOT_DIR%\deploy\data\go-cache\bin"
if not exist "%ROOT_DIR%\server\common\proto\clientpb" mkdir "%ROOT_DIR%\server\common\proto\clientpb"
if not exist "%ROOT_DIR%\server\common\proto\rpcpb" mkdir "%ROOT_DIR%\server\common\proto\rpcpb"

docker run --rm ^
    -e GOPROXY=https://goproxy.cn,direct ^
    -e GOMODCACHE=/go-cache/pkg/mod ^
    -e GOCACHE=/go-cache/go-build ^
    -e GOBIN=/go-cache/bin ^
    -e PATH="/go-cache/bin:/usr/local/go/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin" ^
    -v "%ROOT_DIR%:/workspace" ^
    -v "%ROOT_DIR%\deploy\data\go-cache:/go-cache" ^
    -w /workspace ^
    %GO_BUILDER_IMAGE% sh -c "set -e; apk add --no-cache protobuf protobuf-dev >/dev/null 2>&1 || (sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && apk add --no-cache protobuf protobuf-dev); [ -x /go-cache/bin/protoc-gen-go ] || go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5; [ -x /go-cache/bin/protoc-gen-go-grpc ] || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1; rm -f /workspace/server/common/proto/clientpb/*.pb.go /workspace/server/common/proto/rpcpb/*.pb.go; protoc -I /workspace/protobuf --go_out=/workspace/server/common/proto/clientpb --go_opt=paths=source_relative /workspace/protobuf/client/*.proto; mv /workspace/server/common/proto/clientpb/client/*.pb.go /workspace/server/common/proto/clientpb/ && rmdir /workspace/server/common/proto/clientpb/client; protoc -I /workspace/protobuf --go_out=/workspace/server/common/proto/rpcpb --go_opt=paths=source_relative --go-grpc_out=/workspace/server/common/proto/rpcpb --go-grpc_opt=paths=source_relative /workspace/protobuf/rpc/*.proto; mv /workspace/server/common/proto/rpcpb/rpc/*.pb.go /workspace/server/common/proto/rpcpb/ && rmdir /workspace/server/common/proto/rpcpb/rpc; echo Go Protobuf 生成完成"

if errorlevel 1 (
    echo [错误] Go Protobuf 生成失败！
    set "EXIT_CODE=1"
    goto :finish
)

echo ==================================================
echo [2/2] 生成 Vue 前端静态 Protobuf JS/TS...
echo ==================================================
if not exist "%ROOT_DIR%\client\src\proto" mkdir "%ROOT_DIR%\client\src\proto"

pushd "%ROOT_DIR%\client"
if not exist "node_modules\.bin\pbjs.cmd" (
    echo 正在安装前端 protobufjs 依赖...
    call npm install
    if errorlevel 1 (
        popd
        echo [错误] 前端依赖安装失败！
        set "EXIT_CODE=1"
        goto :finish
    )
)

call npx pbjs -t static-module -w es6 --keep-case -p "%PROTO_DIR%" -o "%ROOT_DIR%\client\src\proto\clientProto.js" "%PROTO_DIR%\client\msgId.proto" "%PROTO_DIR%\client\error.proto" "%PROTO_DIR%\client\common.proto" "%PROTO_DIR%\client\login.proto" "%PROTO_DIR%\client\bag.proto" "%PROTO_DIR%\client\slg_city.proto" "%PROTO_DIR%\client\slg_map.proto" "%PROTO_DIR%\client\slg_cross.proto" "%PROTO_DIR%\client\alliance.proto" "%PROTO_DIR%\client\mail.proto" "%PROTO_DIR%\client\rank.proto" "%PROTO_DIR%\client\chat.proto"
if errorlevel 1 (
    popd
    echo [错误] 前端 clientProto.js 生成失败！
    set "EXIT_CODE=1"
    goto :finish
)

call npx pbts -o "%ROOT_DIR%\client\src\proto\clientProto.d.ts" "%ROOT_DIR%\client\src\proto\clientProto.js"
if errorlevel 1 (
    popd
    echo [错误] 前端 clientProto.d.ts 生成失败！
    set "EXIT_CODE=1"
    goto :finish
)
popd

echo ==================================================
echo 全部 SLG Protobuf 协议导出成功！
echo ==================================================

:finish
echo.
if not defined NO_PAUSE pause
endlocal & exit /b %EXIT_CODE%
