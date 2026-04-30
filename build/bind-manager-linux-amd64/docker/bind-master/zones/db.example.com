; 示例 Zone 文件 — example.com
; 开发环境使用，后续由管理平台自动管理
;
$TTL    604800

@       IN      SOA     ns1.example.com. admin.example.com. (
                    2026043001    ; Serial
                    7200          ; Refresh (2h)
                    3600          ; Retry (1h)
                    1209600       ; Expire (2w)
                    3600          ; Minimum (1h)
)

; 名称服务器
@       IN      NS      ns1.example.com.
@       IN      NS      ns2.example.com.

; 名称服务器 A 记录
ns1     IN      A       172.20.0.2
ns2     IN      A       172.20.0.3

; A 记录
@       IN      A       192.168.1.10
www     IN      A       192.168.1.10
mail    IN      A       192.168.1.20
api     IN      A       192.168.1.30

; CNAME 记录
blog    IN      CNAME   www.example.com.

; MX 记录
@       IN      MX      10      mail.example.com.

; TXT 记录
@       IN      TXT     "v=spf1 mx ~all"
