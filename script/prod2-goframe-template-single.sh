#!/bin/bash

# ========== 配置区域 ==========
SERVERS=("172.31.22.135" "172.31.22.137")
SERVICE_NAME="moor-api-go-prod2"
BUILD_CMD="cd resource/template && pnpm install && pnpm build:h5 && \mv -f dist/* ../public/resource && cd ../../ && gf build"
BIN_NAME="${SERVICE_NAME}"
BUILD_OUTPUT_PATH="bin/linux_amd64/goframe-template-single"
CADDY_CONF="prod2.goframe-template-single.com.caddyfile"
SSH_USER="root"
SSH_OPTIONS="-o ConnectTimeout=30 -o StrictHostKeyChecking=accept-new -o LogLevel=ERROR"
RESTART_DELAY=2

# 调试选项（设置环境变量来启用调试模式）
# DEBUG_MODE=${DEBUG_MODE:-true}           # 是否启用调试模式
# UPDATE_CODE=${UPDATE_CODE:-true}          # 是否更新代码
# SKIP_BUILD=${SKIP_BUILD:-false}           # 是否跳过构建
# DEPLOY_FIRST_ONLY=${DEPLOY_FIRST_ONLY:-false}  # 调试模式下是否只部署到第一台服务器

# ========== 脚本主体 ==========
cd "$(dirname "$0")"
cd ../

# 加载公共部署函数库
source ./script/common.sh

# 执行主部署逻辑（集成安全配置）
main_deploy \
    "${SERVERS[*]}" \
    "$SERVICE_NAME" \
    "$BUILD_CMD" \
    "$BIN_NAME" \
    "$BUILD_OUTPUT_PATH" \
    "$CADDY_CONF" \
    "$SSH_USER" \
    "$SSH_OPTIONS" \
    "$RESTART_DELAY" \
    "${UPDATE_CODE:-true}" \
    "${SKIP_BUILD:-false}" \
    "${DEBUG_MODE:-true}"