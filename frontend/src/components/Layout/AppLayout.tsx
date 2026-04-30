import React, { useEffect, useState } from "react";
import { Outlet, useNavigate, useLocation } from "react-router-dom";
import { Layout, Menu, Typography, theme, Button, Dropdown, message, Tag } from "antd";
import {
  DashboardOutlined,
  GlobalOutlined,
  CloudServerOutlined,
  AuditOutlined,
  SettingOutlined,
  LogoutOutlined,
  UserOutlined,
  TeamOutlined,
  LockOutlined,
} from "@ant-design/icons";
import { getRole, canWrite, isSuperAdmin, roleLabels, roleColors } from "../../utils/permission";

const { Header, Sider, Content } = Layout;
const { Text } = Typography;

const AppLayout: React.FC = () => {
  const [collapsed, setCollapsed] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { token } = theme.useToken();
  const username = localStorage.getItem("username") || "admin";
  const role = getRole();
  const roleLabel = roleLabels[role] || role;

  // 根据角色动态生成菜单项
  const menuItems = [
    {
      key: "/",
      icon: <DashboardOutlined />,
      label: "仪表盘",
    },
    {
      key: "/zones",
      icon: <GlobalOutlined />,
      label: "Zone 管理",
    },
    {
      key: "/servers",
      icon: <CloudServerOutlined />,
      label: "DNS 服务器",
    },
    ...(isSuperAdmin() || role === "audit_admin"
      ? [
          {
            key: "/audit",
            icon: <AuditOutlined />,
            label: "审计日志",
          },
        ]
      : []),
    ...(isSuperAdmin()
      ? [
          {
            key: "/users",
            icon: <TeamOutlined />,
            label: "用户管理",
          },
          {
            key: "/settings",
            icon: <SettingOutlined />,
            label: "系统设置",
          },
        ]
      : []),
  ];

  useEffect(() => {
    const token = localStorage.getItem("token");
    if (!token) {
      navigate("/login", { replace: true });
    }
  }, [navigate]);

  const handleLogout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("username");
    localStorage.removeItem("role");
    message.success("已退出登录");
    navigate("/login", { replace: true });
  };

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Sider
        collapsible
        collapsed={collapsed}
        onCollapse={setCollapsed}
        theme="dark"
        width={220}
      >
        <div
          style={{
            height: 64,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            borderBottom: `1px solid ${token.colorBorderSecondary}`,
          }}
        >
          <Text
            strong
            style={{
              color: "#fff",
              fontSize: collapsed ? 14 : 16,
              whiteSpace: "nowrap",
            }}
          >
            {collapsed ? "DNS" : "BIND 管理平台"}
          </Text>
        </div>

        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>

      <Layout>
        <Header
          style={{
            background: token.colorBgContainer,
            padding: "0 24px",
            borderBottom: `1px solid ${token.colorBorderSecondary}`,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <Text type="secondary">BIND DNS 管理平台 / 内部工具</Text>
          <Dropdown
            menu={{
              items: [
                {
                  key: "profile",
                  icon: <UserOutlined />,
                  label: (
                    <span>
                      {username}{" "}
                      <Tag color={roleColors[role]} style={{ marginLeft: 4 }}>
                        {roleLabel}
                      </Tag>
                    </span>
                  ),
                  disabled: true,
                },
                { type: "divider" },
                {
                  key: "password",
                  icon: <LockOutlined />,
                  label: "修改密码",
                  onClick: () => navigate("/settings"),
                },
                { type: "divider" },
                {
                  key: "logout",
                  icon: <LogoutOutlined />,
                  label: "退出登录",
                  onClick: handleLogout,
                },
              ],
            }}
          >
            <Button type="text" icon={<UserOutlined />}>
              {username}
              <Tag color={roleColors[role]} style={{ marginLeft: 6 }}>
                {roleLabel}
              </Tag>
            </Button>
          </Dropdown>
        </Header>

        <Content
          style={{
            margin: 16,
            padding: 24,
            background: token.colorBgContainer,
            borderRadius: token.borderRadiusLG,
            minHeight: 280,
          }}
        >
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default AppLayout;
