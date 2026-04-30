#!/bin/bash
set -e

# ── 创建日志目录 ──
mkdir -p /var/log/bind
chown -R bind:bind /var/log/bind

# ── 确保 BIND 目录权限 ──
chown -R bind:bind /var/cache/bind
chown -R bind:bind /etc/bind/zones
chmod 755 /etc/bind/zones

# ── Zone 文件语法检查 ──
echo ">>> 检查 Zone 文件语法..."
named-checkzone example.com /etc/bind/zones/db.example.com || echo "⚠️  Zone 文件检查失败（开发阶段可忽略）"
named-checkzone 0.168.192.in-addr.arpa /etc/bind/zones/db.192.168.0 || echo "⚠️  反向区文件检查失败（开发阶段可忽略）"

# ── 启动 SSH ──
echo ">>> 启动 SSH 服务..."
/usr/sbin/sshd -D &

# ── 启动 BIND ──
echo ">>> 启动 BIND (named)..."
/usr/sbin/named -g -u bind -c /etc/bind/named.conf
