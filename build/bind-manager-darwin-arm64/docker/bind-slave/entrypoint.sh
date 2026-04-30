#!/bin/bash
set -e

mkdir -p /var/log/bind
chown -R bind:bind /var/log/bind
chown -R bind:bind /var/cache/bind

echo ">>> 启动 SSH 服务..."
/usr/sbin/sshd -D &

echo ">>> 启动 BIND (named) — Slave 模式..."
/usr/sbin/named -g -u bind -c /etc/bind/named.conf
