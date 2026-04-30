import React, { useEffect, useState } from "react";
import {
  Typography,
  Tabs,
  Card,
  Form,
  Input,
  InputNumber,
  Button,
  message,
  Table,
  Space,
  Popconfirm,
  Tag,
} from "antd";
import { SaveOutlined, KeyOutlined, CloudServerOutlined } from "@ant-design/icons";
import { changePassword, getSettings, updateSetting, SystemSetting } from "../api/settings";
import { updateMasterServer, updateSlaveServer } from "../api/servers";
import { isSuperAdmin } from "../utils/permission";

const { Title } = Typography;

const Settings: React.FC = () => {
  const [settings, setSettings] = useState<SystemSetting[]>([]);
  const [loading, setLoading] = useState(false);
  const [masterForm] = Form.useForm();
  const [slaveForm] = Form.useForm();
  const [passwordForm] = Form.useForm();

  const fetchSettings = async () => {
    if (!isSuperAdmin()) return;
    setLoading(true);
    try {
      const data = await getSettings();
      setSettings(data);
    } catch {
      // 非 super_admin 无权限，静默处理
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchSettings();
  }, []);

  // ── 修改密码 ──
  const handleChangePassword = async (values: any) => {
    try {
      await changePassword(values.old_password, values.new_password);
      message.success("密码已修改");
      passwordForm.resetFields();
    } catch (err: any) {
      message.error(err.response?.data?.detail || "修改失败");
    }
  };

  // ── 更新设置 ──
  const handleUpdateSetting = async (key: string, value: string) => {
    try {
      await updateSetting(key, value);
      message.success("设置已更新");
      fetchSettings();
    } catch {
      message.error("更新失败");
    }
  };

  // ── 更新服务器配置 ──
  const handleUpdateMaster = async (values: any) => {
    try {
      await updateMasterServer(values);
      message.success("Master 配置已更新");
    } catch (err: any) {
      message.error(err.response?.data?.detail || "更新失败");
    }
  };

  const handleUpdateSlave = async (values: any) => {
    try {
      await updateSlaveServer(values);
      message.success("Slave 配置已更新");
    } catch (err: any) {
      message.error(err.response?.data?.detail || "更新失败");
    }
  };

  // ── 设置表格列 ──
  const settingColumns = [
    { title: "配置项", dataIndex: "label", key: "label", width: 200 },
    { title: "键", dataIndex: "key", key: "key", width: 200 },
    {
      title: "值",
      dataIndex: "value",
      key: "value",
      render: (value: string, record: SystemSetting) => (
        <Input
          defaultValue={value}
          size="small"
          style={{ width: 200 }}
          onPressEnter={(e) =>
            handleUpdateSetting(record.key, (e.target as HTMLInputElement).value)
          }
          suffix={
            <Button
              type="link"
              size="small"
              icon={<SaveOutlined />}
              onClick={(e) => {
                const input = (e.target as HTMLElement)
                  .closest?.(".ant-input-affix-wrapper")
                  ?.querySelector("input") as HTMLInputElement;
                handleUpdateSetting(record.key, input?.value || value);
              }}
            />
          }
        />
      ),
    },
    { title: "更新时间", dataIndex: "updated_at", key: "updated_at", width: 180 },
  ];

  // ── Tab 配置 ──
  const tabItems = [
    {
      key: "password",
      label: (
        <span>
          <KeyOutlined /> 修改密码
        </span>
      ),
      children: (
        <Card style={{ maxWidth: 480 }}>
          <Form
            form={passwordForm}
            layout="vertical"
            onFinish={handleChangePassword}
          >
            <Form.Item
              name="old_password"
              label="当前密码"
              rules={[{ required: true, message: "请输入当前密码" }]}
            >
              <Input.Password />
            </Form.Item>
            <Form.Item
              name="new_password"
              label="新密码"
              rules={[
                { required: true, message: "请输入新密码" },
                { min: 6, message: "密码至少 6 位" },
              ]}
            >
              <Input.Password />
            </Form.Item>
            <Form.Item
              name="confirm_password"
              label="确认新密码"
              dependencies={["new_password"]}
              rules={[
                { required: true, message: "请确认新密码" },
                ({ getFieldValue }: any) => ({
                  validator(_: any, value: string) {
                    if (!value || getFieldValue("new_password") === value) {
                      return Promise.resolve();
                    }
                    return Promise.reject(new Error("两次输入的密码不一致"));
                  },
                }),
              ]}
            >
              <Input.Password />
            </Form.Item>
            <Form.Item>
              <Button type="primary" htmlType="submit">
                修改密码
              </Button>
            </Form.Item>
          </Form>
        </Card>
      ),
    },
    ...(isSuperAdmin()
      ? [
          {
            key: "master",
            label: (
              <span>
                <CloudServerOutlined /> Master 配置
              </span>
            ),
            children: (
              <Card style={{ maxWidth: 600 }}>
                <Form
                  form={masterForm}
                  layout="vertical"
                  onFinish={handleUpdateMaster}
                  initialValues={{
                    host: "172.20.0.2",
                    port: 2222,
                    user: "root",
                    password: "",
                    zone_dir: "/etc/bind/zones",
                    named_conf_path: "/etc/bind/named.conf.local",
                  }}
                >
                  <Form.Item name="host" label="主机地址" rules={[{ required: true }]}>
                    <Input />
                  </Form.Item>
                  <Form.Item name="port" label="SSH 端口" rules={[{ required: true }]}>
                    <InputNumber min={1} max={65535} style={{ width: "100%" }} />
                  </Form.Item>
                  <Form.Item name="user" label="SSH 用户" rules={[{ required: true }]}>
                    <Input />
                  </Form.Item>
                  <Form.Item name="password" label="SSH 密码" rules={[{ required: true }]}>
                    <Input.Password />
                  </Form.Item>
                  <Form.Item name="zone_dir" label="区文件目录">
                    <Input placeholder="/etc/bind/zones" />
                  </Form.Item>
                  <Form.Item name="named_conf_path" label="named.conf.local 路径">
                    <Input placeholder="/etc/bind/named.conf.local" />
                  </Form.Item>
                  <Form.Item>
                    <Button type="primary" htmlType="submit">
                      保存 Master 配置
                    </Button>
                  </Form.Item>
                </Form>
              </Card>
            ),
          },
          {
            key: "slave",
            label: (
              <span>
                <CloudServerOutlined /> Slave 配置
              </span>
            ),
            children: (
              <Card style={{ maxWidth: 600 }}>
                <Form
                  form={slaveForm}
                  layout="vertical"
                  onFinish={handleUpdateSlave}
                  initialValues={{
                    host: "172.20.0.3",
                    port: 2223,
                    user: "root",
                    password: "",
                    zone_dir: "/etc/bind/zones",
                    named_conf_path: "/etc/bind/named.conf.local",
                  }}
                >
                  <Form.Item name="host" label="主机地址" rules={[{ required: true }]}>
                    <Input />
                  </Form.Item>
                  <Form.Item name="port" label="SSH 端口" rules={[{ required: true }]}>
                    <InputNumber min={1} max={65535} style={{ width: "100%" }} />
                  </Form.Item>
                  <Form.Item name="user" label="SSH 用户" rules={[{ required: true }]}>
                    <Input />
                  </Form.Item>
                  <Form.Item name="password" label="SSH 密码" rules={[{ required: true }]}>
                    <Input.Password />
                  </Form.Item>
                  <Form.Item name="zone_dir" label="区文件目录">
                    <Input placeholder="/etc/bind/zones" />
                  </Form.Item>
                  <Form.Item name="named_conf_path" label="named.conf.local 路径">
                    <Input placeholder="/etc/bind/named.conf.local" />
                  </Form.Item>
                  <Form.Item>
                    <Button type="primary" htmlType="submit">
                      保存 Slave 配置
                    </Button>
                  </Form.Item>
                </Form>
              </Card>
            ),
          },
          {
            key: "params",
            label: "系统参数",
            children: (
              <Table
                columns={settingColumns}
                dataSource={settings}
                rowKey="id"
                loading={loading}
                pagination={false}
                size="small"
              />
            ),
          },
        ]
      : []),
  ];

  return (
    <div>
      <Title level={4} style={{ marginTop: 0 }}>
        系统设置
      </Title>
      <Tabs items={tabItems} />
    </div>
  );
};

export default Settings;
