FROM debian:bookworm-slim

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y \
    bind9 \
    bind9utils \
    bind9-doc \
    openssh-server \
    sudo \
    vim \
    dnsutils \
    net-tools \
    && rm -rf /var/lib/apt/lists/*

# ── SSH 配置（开发环境专用） ──
RUN mkdir /var/run/sshd && \
    echo 'root:bindadmin' | chpasswd && \
    sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin yes/' /etc/ssh/sshd_config && \
    sed -i 's/#PasswordAuthentication yes/PasswordAuthentication yes/' /etc/ssh/sshd_config && \
    echo 'AllowUsers root' >> /etc/ssh/sshd_config

# ── BIND 配置文件 ──
COPY named.conf /etc/bind/named.conf
COPY named.conf.options /etc/bind/named.conf.options
COPY named.conf.local /etc/bind/named.conf.local

# ── Zone 文件 ──
RUN mkdir -p /etc/bind/zones
COPY zones/db.example.com /etc/bind/zones/db.example.com
RUN chown -R bind:bind /etc/bind/zones

# ── rndc 密钥 ──
RUN rndc-confgen -a -c /etc/bind/rndc.key && \
    chown bind:bind /etc/bind/rndc.key && \
    chmod 640 /etc/bind/rndc.key

# ── 启动脚本 ──
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 53/udp 53/tcp 22

ENTRYPOINT ["/entrypoint.sh"]
