#!/usr/bin/env bash
# BIND Manager 卸载脚本
set -euo pipefail

INSTALL_DIR="/opt/bind-manager"
SERVICE_NAME="bind-manager"

if [ "$(id -u)" -ne 0 ]; then
    echo "❌ 请使用 root 或 sudo 运行此脚本"
    exit 1
fi

echo "⚠️  正在卸载 BIND Manager..."

# 停止并禁用服务
if systemctl is-active --quiet "${SERVICE_NAME}" 2>/dev/null; then
    systemctl stop "${SERVICE_NAME}"
    echo "✅ 服务已停止"
fi

if systemctl is-enabled --quiet "${SERVICE_NAME}" 2>/dev/null; then
    systemctl disable "${SERVICE_NAME}"
    echo "✅ 服务已禁用"
fi

# 删除服务文件
rm -f "/etc/systemd/system/${SERVICE_NAME}.service"
systemctl daemon-reload

# 删除安装目录
if [ -d "${INSTALL_DIR}" ]; then
    rm -rf "${INSTALL_DIR}"
    echo "✅ 安装目录已删除: ${INSTALL_DIR}"
fi

echo "✅ 卸载完成"
