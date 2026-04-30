#!/usr/bin/env bash
# BIND Manager 安装脚本
set -euo pipefail

INSTALL_DIR="/opt/bind-manager"
SERVICE_NAME="bind-manager"
BINARY="bin/bind-manager"
ENV_FILE="bind-manager.env"

# 检查运行环境
if [ "$(id -u)" -ne 0 ]; then
    echo "❌ 请使用 root 或 sudo 运行此脚本"
    exit 1
fi

echo "🔧 安装 BIND Manager 到 ${INSTALL_DIR}..."

# 创建用户
if ! id -u bindmgr &>/dev/null; then
    useradd --system --no-create-home --shell /usr/sbin/nologin bindmgr
    echo "✅ 创建系统用户: bindmgr"
fi

# 创建目录
mkdir -p "${INSTALL_DIR}/bin"
mkdir -p "${INSTALL_DIR}/deploy"

# 复制文件
cp "$(dirname "$0")/../${BINARY}" "${INSTALL_DIR}/bin/"
chmod +x "${INSTALL_DIR}/bin/bind-manager"

if [ -f "$(dirname "$0")/../${ENV_FILE}" ]; then
    cp "$(dirname "$0")/../${ENV_FILE}" "${INSTALL_DIR}/.env"
    echo "✅ 已复制 .env 配置文件，请编辑 ${INSTALL_DIR}/.env"
fi

# 安装 systemd 服务
if [ -f "$(dirname "$0")/../deploy/bind-manager.service" ]; then
    cp "$(dirname "$0")/../deploy/bind-manager.service" "/etc/systemd/system/${SERVICE_NAME}.service"
    systemctl daemon-reload
    echo "✅ systemd 服务已安装"
fi

# 设置权限
chown -R bindmgr:bindmgr "${INSTALL_DIR}"

echo ""
echo "✅ 安装完成！"
echo ""
echo "下一步："
echo "  1. 编辑配置:  vi ${INSTALL_DIR}/.env"
echo "  2. 启动服务:  systemctl start ${SERVICE_NAME}"
echo "  3. 查看状态:  systemctl status ${SERVICE_NAME}"
echo "  4. 开机自启:  systemctl enable ${SERVICE_NAME}"
echo ""
echo "日志查看:  journalctl -u ${SERVICE_NAME} -f"
