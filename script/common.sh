#!/bin/bash

# 公共部署函数库
# 包含所有部署脚本的共用逻辑

# 颜色输出函数
print_info() {
    echo -e "\033[34m[INFO]\033[0m $1"
}

print_success() {
    echo -e "\033[32m[SUCCESS]\033[0m $1"
}

print_warning() {
    echo -e "\033[33m[WARNING]\033[0m $1"
}

print_error() {
    echo -e "\033[31m[ERROR]\033[0m $1"
}

# 调试输出函数
print_debug() {
    if [ "${DEBUG_MODE:-true}" = "true" ]; then
        echo -e "\033[35m[DEBUG]\033[0m $1"
    fi
}

# 代码更新函数
update_code() {
    local UPDATE_CODE="${1:-true}"

    if [ "$UPDATE_CODE" = "true" ]; then
        print_info "正在更新代码..."
        print_debug "执行: git reset --hard HEAD"
        git reset --hard HEAD

        print_debug "执行: git pull"
        git pull
        git --no-pager log -3

        print_success "代码更新完成"
    else
        print_warning "跳过代码更新（调试模式）"
    fi
}

# 安装rsync函数
install_rsync() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3

    print_info "检查rsync是否已安装..."
    print_debug "SSH用户: $SSH_USER"
    print_debug "SSH服务器: $SERVER"
    print_debug "SSH选项: '$SSH_OPTIONS'"
    print_debug "完整SSH命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"command -v rsync > /dev/null 2>&1\""
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v rsync > /dev/null 2>&1"; then
        print_success "rsync 已安装"
        return 0
    fi

    print_info "rsync 未安装，开始安装..."

    # 检测系统类型并安装rsync
    print_debug "检测系统类型 - SSH命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"command -v dnf > /dev/null 2>&1\""
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v dnf > /dev/null 2>&1"; then
        # 使用 dnf (Fedora/CentOS 8+)
        print_info "检测到使用 dnf 的系统，安装 rsync..."
        print_debug "安装命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"dnf update -y && dnf install -y rsync\""
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "dnf update -y && dnf install -y rsync"
    elif ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v yum > /dev/null 2>&1"; then
        # 使用 yum (CentOS/RHEL 7)
        print_info "检测到使用 yum 的系统，安装 rsync..."
        print_debug "安装命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"yum update -y && yum install -y rsync\""
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "yum update -y && yum install -y rsync"
    elif ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v apt-get > /dev/null 2>&1"; then
        # Ubuntu/Debian
        print_info "检测到 Ubuntu/Debian 系统，使用 apt 安装 rsync..."
        print_debug "安装命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"apt update -y && apt install -y rsync\""
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "apt update -y && apt install -y rsync"
    else
        print_error "错误: 不支持的Linux发行版，无法自动安装rsync"
        print_debug "所有包管理器检测失败"
        return 1
    fi

    # 验证安装
    print_debug "验证安装 - SSH命令: ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} \"command -v rsync > /dev/null 2>&1\""
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v rsync > /dev/null 2>&1"; then
        print_success "rsync 安装成功"
        return 0
    else
        print_error "错误: rsync 安装失败"
        return 1
    fi
}

# 安装Caddy函数
install_caddy() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3

    print_info "检查Caddy是否已安装..."
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v caddy > /dev/null 2>&1"; then
        print_success "Caddy 已安装"
        return 0
    fi

    print_info "Caddy 未安装，开始安装..."

    # 检测系统类型并安装Caddy
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v dnf > /dev/null 2>&1"; then
        # 使用 dnf (Fedora/CentOS 8+)
        print_info "检测到使用 dnf 的系统，安装 Caddy..."
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
            dnf update -y
            dnf install -y 'dnf-command(copr)'
            dnf copr enable -y @caddy/caddy
            dnf install -y caddy
        "
    elif ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v yum > /dev/null 2>&1"; then
        # 使用 yum (CentOS/RHEL 7)
        print_info "检测到使用 yum 的系统，安装 Caddy..."
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
            yum update -y
            yum install -y yum-utils
            yum-config-manager --add-repo https://dl.cloudsmith.io/public/caddy/stable/rpm.repo
            yum install -y caddy
        "
    elif ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v apt-get > /dev/null 2>&1"; then
        # Ubuntu/Debian
        print_info "检测到 Ubuntu/Debian 系统，使用 apt 安装 Caddy..."
        ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
            apt update -y
            apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
            curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
            curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list
            apt update -y
            apt install -y caddy
        "
    else
        print_error "错误: 不支持的Linux发行版，无法自动安装Caddy"
        return 1
    fi

    # 验证安装
    if ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "command -v caddy > /dev/null 2>&1"; then
        print_success "Caddy 安装成功"
        return 0
    else
        print_error "错误: Caddy 安装失败"
        return 1
    fi
}

# 创建或配置www用户（最小权限原则）
setup_www_user() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3

    print_info "配置www用户（最小权限）..."

    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
        # 检查www用户是否存在
        if ! id www >/dev/null 2>&1; then
            echo '创建www用户（仅运行权限）...'
            useradd -r -s /sbin/nologin -d /nonexistent www
            usermod -c 'Application Runtime User' www
            echo 'www用户创建完成'
        else
            echo 'www用户已存在，跳过创建'
        fi

        # 确保/opt目录存在并有正确权限
        mkdir -p /opt/ 2>/dev/null || true
        chmod 755 /opt/ 2>/dev/null || true

        echo 'www用户配置完成（最小权限）'
    "
}

# 优化网络配置（幂等设计，可重复执行）
setup_network_optimization() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3

    print_info "检查并优化服务器网络配置..."

    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
        set -e

        # 检查是否已经优化过
        if [ -f '/etc/sysctl.d/99-caddy-network-optimization.conf' ] && \
           grep -q 'net.core.rmem_max = 16777216' '/etc/sysctl.d/99-caddy-network-optimization.conf' 2>/dev/null; then
            echo '网络优化配置已存在，跳过创建'
            # 重新应用配置以确保生效
            sysctl -p /etc/sysctl.d/99-caddy-network-optimization.conf > /dev/null 2>&1 || true
        else
            echo '创建网络优化配置文件...'
            cat > /etc/sysctl.d/99-caddy-network-optimization.conf << 'EOF'
# Caddy网络缓冲区优化配置
# 解决Caddy接收缓冲区大小警告

# 增加网络缓冲区大小
net.core.rmem_max = 16777216
net.core.wmem_max = 16777216
net.core.netdev_max_backlog = 5000

# TCP缓冲区配置
net.ipv4.tcp_rmem = 4096 87380 16777216
net.ipv4.tcp_wmem = 4096 65536 16777216

# TCP连接优化
net.ipv4.tcp_congestion_control = bbr
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 65535

# 文件描述符限制
fs.file-max = 1000000
EOF

        echo '应用网络配置...'
        sysctl -p /etc/sysctl.d/99-caddy-network-optimization.conf > /dev/null

        echo '设置文件描述符限制...'
        # 避免重复追加，先检查是否已存在
        if ! grep -q 'nofile 65535' /etc/security/limits.conf 2>/dev/null; then
            echo '* soft nofile 65535' >> /etc/security/limits.conf 2>/dev/null || true
            echo '* hard nofile 65535' >> /etc/security/limits.conf 2>/dev/null || true
        fi

        echo '网络优化完成！'
    "

    if [ $? -eq 0 ]; then
        print_success "服务器 $SERVER 网络优化完成"
    else
        print_warning "服务器 $SERVER 网络优化部分失败，但继续部署"
    fi
}

# 设置应用权限
setup_permissions() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3
    local REMOTE_BASE_DIR=$4

    print_info "设置目录权限和用户..."

    # 统一管理所有权限设置
    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
        echo '创建系统用户...'
        if ! id caddy >/dev/null 2>&1; then
            useradd -r -s /sbin/nologin caddy
            echo 'caddy用户创建完成'
        else
            echo 'caddy用户已存在'
        fi

        if ! id www >/dev/null 2>&1; then
            useradd -r -s /sbin/nologin www
            echo 'www用户创建完成'
        else
            echo 'www用户已存在'
        fi

        echo '设置基础目录权限...'
        chown -R www:www $REMOTE_BASE_DIR/
        # 给目录添加执行权限
        find $REMOTE_BASE_DIR/ -type d -exec chmod 705 {} \;
        # 文件保持原权限
        find $REMOTE_BASE_DIR/ -type f -exec chmod 604 {} \;

        find $REMOTE_BASE_DIR/bin/ -type f -exec chmod 704 {} \;

        touch $REMOTE_BASE_DIR/log/access.log 2>/dev/null || true
        chown caddy:caddy $REMOTE_BASE_DIR/log/access.log 2>/dev/null || true
        chmod 640 $REMOTE_BASE_DIR/log/access.log 2>/dev/null || true

        echo '权限设置验证:'
        echo '- 基础目录权限:'
        ls -ld $REMOTE_BASE_DIR/ $REMOTE_BASE_DIR/bin/ $REMOTE_BASE_DIR/etc/
        echo '- 应用目录权限:'
        ls -ld $REMOTE_BASE_DIR/data/ $REMOTE_BASE_DIR/log/
        echo '- 日志文件权限:'
        ls -l $REMOTE_BASE_DIR/log/access.log
    "
}

# 创建远程目录结构函数
create_remote_dirs() {
    local SERVER=$1
    local SSH_USER=$2
    local SSH_OPTIONS=$3
    local REMOTE_BASE_DIR=$4

    print_info "创建远程目录结构..."
    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
        # 只负责创建基础目录结构，权限设置交给 setup_permissions()
        mkdir -p $REMOTE_BASE_DIR/bin/ \
                 $REMOTE_BASE_DIR/etc/ \
                 $REMOTE_BASE_DIR/log/ \
                 $REMOTE_BASE_DIR/script/ \
                 $REMOTE_BASE_DIR/source/ \
                 $REMOTE_BASE_DIR/data/ \
                 $REMOTE_BASE_DIR/data/upload/

        echo '远程目录结构创建完成:'
        ls -la $REMOTE_BASE_DIR/
    "
}

# 部署到单个服务器的主要函数
deploy_to_server() {
    local SERVER=$1
    local IS_FIRST=$2
    local SERVICE_NAME=$3
    local SERVICE_FILE=$4
    local REMOTE_BASE_DIR=$5
    local BUILD_OUTPUT_PATH=$6
    local BIN_NAME=$7
    local SSH_USER=$8
    local SSH_OPTIONS=$9
    local RESTART_DELAY=${10}
    local DEPLOY_CADDY=${11}
    local CADDY_CONF=${12}

    print_info "=========================================="
    print_info "正在部署到服务器: $SERVER"
    print_info "=========================================="

    print_debug "部署服务器: $SERVER"
    print_debug "SSH用户: $SSH_USER"
    print_debug "SSH选项: $SSH_OPTIONS"

    # 检查服务器是否可达
    if ! ping -c 1 -W 2 $SERVER &> /dev/null; then
        print_warning "警告: 服务器 $SERVER 不可达，跳过部署"
        return 1
    fi

    # 配置www用户
    if ! setup_www_user $SERVER $SSH_USER "$SSH_OPTIONS"; then
        print_error "错误: www用户配置失败，无法继续部署"
        return 1
    fi

    # 优化网络配置（失败不影响部署）
    if ! setup_network_optimization $SERVER $SSH_USER "$SSH_OPTIONS"; then
        print_warning "警告: 网络优化失败，但继续部署"
    fi

    # 确保rsync已安装
    if ! install_rsync $SERVER $SSH_USER "$SSH_OPTIONS"; then
        print_error "错误: rsync安装失败，无法继续部署"
        return 1
    fi

    # 创建远程目录结构
    create_remote_dirs $SERVER $DEPLOY_USER "$SSH_OPTIONS" $REMOTE_BASE_DIR

    # 创建系统目录
    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "mkdir -p /etc/systemd/system/"

    # 使用rsync同步二进制文件
    print_info "同步应用二进制文件..."
    rsync -avz -e "ssh $SSH_OPTIONS" --progress $BUILD_OUTPUT_PATH $SSH_USER@$SERVER:$REMOTE_BASE_DIR/bin/$BIN_NAME

    # 设置二进制文件权限（root所有，www用户可执行）
    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "chown root:root $REMOTE_BASE_DIR/bin/$BIN_NAME && chmod 755 $REMOTE_BASE_DIR/bin/$BIN_NAME"

    # 使用rsync同步systemd服务文件
    print_info "同步systemd服务文件..."
    rsync -avz -e "ssh $SSH_OPTIONS" --progress ./script/$SERVICE_FILE $SSH_USER@$SERVER:/etc/systemd/system/$SERVICE_NAME.service

    # 设置应用权限（每次部署都必须执行）
    if ! setup_permissions $SERVER $SSH_USER "$SSH_OPTIONS" $REMOTE_BASE_DIR; then
        print_warning "警告: 权限设置失败，但继续部署应用"
    fi

    # 在所有服务器上安装Caddy（如果启用）
    if [ "$DEPLOY_CADDY" == "true" ]; then
        print_info "处理Caddy配置..."

        # 安装Caddy（如果需要）
        if ! install_caddy $SERVER $SSH_USER "$SSH_OPTIONS"; then
            print_warning "警告: Caddy安装失败，跳过Caddy配置"
        else
            # 同步Caddy配置文件（失败也不影响应用部署）
            print_info "同步Caddy配置文件到 /etc/caddy/Caddyfile.d/ ..."
            if ! rsync -avz -e "ssh $SSH_OPTIONS" --progress ./script/$CADDY_CONF $SSH_USER@$SERVER:/etc/caddy/Caddyfile.d/$CADDY_CONF; then
                print_warning "警告: Caddy配置文件同步失败，但应用部署继续"
            else
                # 设置配置文件权限
                ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
                    chown caddy:caddy /etc/caddy/Caddyfile.d/$CADDY_CONF 2>/dev/null || true
                    chmod 644 /etc/caddy/Caddyfile.d/$CADDY_CONF 2>/dev/null || true
                " || print_warning "警告: Caddy配置文件权限设置失败"
            fi
        fi
    fi

    # 在服务器上执行部署命令
    print_info "在服务器上执行部署操作..."
    ssh $SSH_OPTIONS ${SSH_USER}@${SERVER} "
        set -e

        echo '重新加载systemd配置...'
        systemctl daemon-reload

        echo '启用应用服务...'
        systemctl enable $SERVICE_NAME || echo '服务启用完成或已存在'

        echo '重启应用服务...'
        systemctl restart $SERVICE_NAME

        # 重新加载Caddy配置（如果启用）
        if [ '$DEPLOY_CADDY' == 'true' ]; then
            echo '重新加载Caddy配置...'
            if ! systemctl reload caddy; then
                echo 'Caddy重新加载失败，尝试重启...'
                systemctl restart caddy
            fi
        fi

        sleep $RESTART_DELAY

        echo '=== $SERVICE_NAME 服务状态 ==='
        if systemctl is-active $SERVICE_NAME >/dev/null 2>&1; then
            systemctl status $SERVICE_NAME --no-pager -l
        else
            echo '服务未运行！'
            journalctl -u $SERVICE_NAME -n 20 --no-pager
            return 1
        fi

        if [ '$DEPLOY_CADDY' == 'true' ]; then
            echo '=== Caddy 服务状态 ==='
            if systemctl is-active caddy >/dev/null 2>&1; then
                systemctl status caddy --no-pager -l
            else
                echo 'Caddy服务未运行！'
                journalctl -u caddy -n 50 --no-pager
            fi
        fi
    "

    print_success "服务器 $SERVER 部署完成！"
    return 0
}


# 主部署函数
main_deploy() {
    local SERVERS_STR="$1"
    local SERVICE_NAME="$2"
    local BUILD_CMD="$3"
    local BIN_NAME="$4"
    local BUILD_OUTPUT_PATH="$5"
    local CADDY_CONF="$6"
    local SSH_USER="$7"
    local SSH_OPTIONS="$8"
    local RESTART_DELAY="$9"
    local UPDATE_CODE="${10}"
    local SKIP_BUILD="${11}"
    local DEBUG_MODE="${12}"

    # 解析服务器列表
    local SERVERS=($SERVERS_STR)
    local SERVICE_FILE="${SERVICE_NAME}.service"
    local REMOTE_BASE_DIR="/opt/${SERVICE_NAME}"
    local DEPLOY_USER="root"

    # 检查Caddy配置文件是否存在
    local DEPLOY_CADDY="false"
    if [ -f "./script/$CADDY_CONF" ]; then
        print_info "检测到Caddy配置文件，将部署Caddy配置"
        DEPLOY_CADDY="true"
    else
        print_info "未找到Caddy配置文件，跳过Caddy配置部署"
    fi

    # 设置全局调试模式
    export DEBUG_MODE="${DEBUG_MODE:-true}"

    print_debug "调试模式已启用"
    print_debug "更新代码: $UPDATE_CODE"
    print_debug "跳过构建: $SKIP_BUILD"
    print_debug "SSH用户: $SSH_USER"
    print_debug "SSH选项: '$SSH_OPTIONS'"
    print_debug "SSH选项长度: ${#SSH_OPTIONS}"

    # 显示部署信息
    print_info "========== 部署信息 =========="
    print_info "目标服务器: ${SERVERS[*]}"
    print_info "服务名称: $SERVICE_NAME"
    print_info "服务文件: $SERVICE_FILE"
    print_info "二进制文件: $BIN_NAME"
    print_info "构建命令: $BUILD_CMD"
    print_info "构建输出路径: $BUILD_OUTPUT_PATH"
    print_info "远程目录: $REMOTE_BASE_DIR"
    print_info "远程子目录: bin, etc, log, script, source, data, data/upload"
    print_info "更新代码: $UPDATE_CODE"
    print_info "跳过构建: $SKIP_BUILD"
    print_info "调试模式: $DEBUG_MODE"
    if [ "$DEPLOY_CADDY" == "true" ]; then
        print_info "Caddy配置文件: $CADDY_CONF"
        print_info "Caddy配置目录: /etc/caddy/Caddyfile.d/"
    else
        print_info "Caddy配置: 未找到配置文件，跳过部署"
    fi
    print_info "=============================="
    echo ""

    # 更新代码
    update_code "$UPDATE_CODE"

    # 执行构建
    if [ -n "$BUILD_CMD" ] && [ "$SKIP_BUILD" != "true" ]; then
        print_info "正在构建项目..."
        print_info "执行构建命令: $BUILD_CMD"
        print_debug "开始执行构建命令..."

        if [ "${DEBUG_MODE}" == "true" ]; then
            print_debug "调试模式: 显示详细构建输出"
            eval $BUILD_CMD
        else
            print_debug "正常模式: 只显示构建错误"
            eval $BUILD_CMD 2>&1 | grep -E "(ERROR|FATAL|error|Error)" || true
        fi

        print_success "构建完成"
    elif [ "$SKIP_BUILD" == "true" ]; then
        print_warning "跳过构建步骤（调试模式）"
    else
        print_info "跳过构建步骤，使用现有构建文件"
    fi

    # 检查构建输出文件是否存在
    if [ ! -f "$BUILD_OUTPUT_PATH" ]; then
        print_error "错误: 构建输出文件不存在: $BUILD_OUTPUT_PATH"
        print_error "请检查 BUILD_OUTPUT_PATH 配置是否正确"
        if [ "${DEBUG_MODE}" == "true" ]; then
            print_debug "当前目录文件列表:"
            ls -la
            print_debug "目标路径父目录:"
            ls -la $(dirname "$BUILD_OUTPUT_PATH") 2>/dev/null || echo "目录不存在"
        fi
        exit 1
    fi

    print_success "构建文件确认存在: $BUILD_OUTPUT_PATH"

    # 检查必要的文件是否存在
    if [ ! -f "./script/$SERVICE_FILE" ]; then
        print_error "错误: 找不到 $SERVICE_FILE 文件"
        if [ "${DEBUG_MODE}" == "true" ]; then
            print_debug "script目录文件列表:"
            ls -la ./script/
        fi
        exit 1
    fi

    # 在调试模式下，可以选择只部署到第一台服务器
    if [ "${DEBUG_MODE}" == "true" ] && [ "${DEPLOY_FIRST_ONLY:-false}" == "true" ]; then
        print_warning "调试模式: 只部署到第一台服务器"
        SERVERS=("${SERVERS[0]}")
    fi

    # 遍历所有服务器进行部署（所有服务器执行相同操作）
    SUCCESS_COUNT=0
    for i in "${!SERVERS[@]}"; do
        print_debug "准备部署到服务器: ${SERVERS[$i]} (索引: $i)"
        # 所有服务器都执行相同操作
        if deploy_to_server "${SERVERS[$i]}" "true" "$SERVICE_NAME" "$SERVICE_FILE" "$REMOTE_BASE_DIR" "$BUILD_OUTPUT_PATH" "$BIN_NAME" "$SSH_USER" "$SSH_OPTIONS" "$RESTART_DELAY" "$DEPLOY_CADDY" "$CADDY_CONF" || true; then
            ((SUCCESS_COUNT++))
        else
            print_error "服务器 ${SERVERS[$i]} 部署失败，继续部署下一台服务器..."
        fi
        echo ""
    done

    print_success "部署完成！成功部署到 $SUCCESS_COUNT/${#SERVERS[@]} 台服务器"
}

