#!/bin/bash

  # 遇到错误立即退出

# ========== 配置区域 ==========
# 服务器列表
SERVERS=("127.0.0.1")

# 服务配置
SERVICE_NAME="dev-goframe-template-single"  # 服务名称，用于拼接其他路径

# 构建配置
BUILD_CMD="cd resource/template && pnpm install && pnpm build:h5 && \mv -f dist/* ../public/resource && cd ../../ && gf build"  # 构建命令，可以根据项目类型修改
BIN_NAME="${SERVICE_NAME}"  # 二进制文件名,service中启动的 bin/${BIN_NAME} 名称
BUILD_OUTPUT_PATH="bin/linux_amd64/goframe-template-single"  # 构建输出路径，根据项目类型调整

# Caddy配置（可选）
CADDY_CONF="dev.goframe-template-single.com.caddyfile"  # Caddy配置文件，如果不存在则跳过Caddy部署

# SSH配置
SSH_USER="root"
SSH_OPTIONS="-o ConnectTimeout=30 -o StrictHostKeyChecking=accept-new -o LogLevel=ERROR"

# 部署选项
RESTART_DELAY=2    # 重启后等待时间（秒）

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

# 执行主部署逻辑（直接传递参数）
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