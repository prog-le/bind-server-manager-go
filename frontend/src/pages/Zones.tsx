import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  Table,
  Button,
  Tag,
  Space,
  Typography,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  message,
} from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import type { ColumnsType } from "antd/es/table";
import { canWrite } from "../utils/permission";

import { listZones, createZone, reloadZone, deleteZone } from "../api/zones";
import type { Zone } from "../types/zone";

const { Title } = Typography;

const statusColors: Record<string, string> = {
  active: "green",
  inactive: "default",
  error: "red",
};

const Zones: React.FC = () => {
  const [zones, setZones] = useState<Zone[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [modalOpen, setModalOpen] = useState(false);
  const [form] = Form.useForm();
  const navigate = useNavigate();

  const fetchZones = async () => {
    setLoading(true);
    try {
      const res = await listZones({ page, page_size: 20 });
      setZones(res.data);
      setTotal(res.total);
    } catch {
      message.error("获取 Zone 列表失败");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchZones();
  }, [page]);

  const handleCreate = async () => {
    try {
      const values = await form.validateFields();
      await createZone(values);
      message.success("Zone 创建成功");
      setModalOpen(false);
      form.resetFields();
      fetchZones();
    } catch (err: any) {
      if (err.response) {
        message.error(err.response.data?.detail || "创建失败");
      }
    }
  };

  const handleReload = async (id: number, name: string) => {
    try {
      await reloadZone(id);
      message.success(`Zone "${name}" 已重新加载`);
    } catch (err: any) {
      message.error(err.response?.data?.detail || "reload 失败");
    }
  };

  const handleDelete = (id: number, name: string) => {
    Modal.confirm({
      title: "确认删除",
      content: `确定要删除 Zone "${name}" 吗？此操作不可撤销。`,
      okText: "确认删除",
      okType: "danger",
      cancelText: "取消",
      onOk: async () => {
        try {
          await deleteZone(id);
          message.success("Zone 已删除");
          fetchZones();
        } catch {
          message.error("删除失败");
        }
      },
    });
  };

  const columns: ColumnsType<Zone> = [
    {
      title: "域名",
      dataIndex: "name",
      key: "name",
      render: (name: string, record: Zone) => (
        <a onClick={() => navigate(`/zones/${record.id}`)}>{name}</a>
      ),
    },
    {
      title: "类型",
      dataIndex: "zone_type",
      key: "zone_type",
      width: 100,
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status: string) => (
        <Tag color={statusColors[status]}>{status}</Tag>
      ),
    },
    {
      title: "Serial",
      dataIndex: "serial_number",
      key: "serial_number",
      width: 140,
    },
    {
      title: "SOA",
      key: "soa",
      render: (_: any, record: Zone) => (
        <Space size={0}>
          <div style={{ fontSize: 12 }}>NS: {record.primary_ns}</div>
          <div style={{ fontSize: 12 }}>TTL: {record.default_ttl}s</div>
        </Space>
      ),
    },
    {
      title: "更新时间",
      dataIndex: "updated_at",
      key: "updated_at",
      width: 180,
      render: (t: string) => new Date(t).toLocaleString("zh-CN"),
    },
    {
      title: "操作",
      key: "actions",
      width: 200,
      render: (_: any, record: Zone) => (
        canWrite() ? (
          <Space>
            <Button
              size="small"
              icon={<ReloadOutlined />}
              onClick={() => handleReload(record.id, record.name)}
            >
              Reload
            </Button>
            <Button
              size="small"
              danger
              onClick={() => handleDelete(record.id, record.name)}
            >
              删除
            </Button>
          </Space>
        ) : (
          <Tag>只读</Tag>
        )
      ),
    },
  ];

  return (
    <div>
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          marginBottom: 16,
        }}
      >
        <Title level={4} style={{ margin: 0 }}>
          Zone 管理
        </Title>
        {canWrite() && (
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setModalOpen(true)}>
            新建 Zone
          </Button>
        )}
      </div>

      <Table
        columns={columns}
        dataSource={zones}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          pageSize: 20,
          total,
          onChange: setPage,
          showTotal: (t) => `共 ${t} 个 Zone`,
        }}
      />

      {/* 新建 Zone 弹窗 */}
      <Modal
        title="新建 Zone"
        open={modalOpen}
        onOk={handleCreate}
        onCancel={() => {
          setModalOpen(false);
          form.resetFields();
        }}
        okText="创建"
        cancelText="取消"
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="域名"
            rules={[
              { required: true, message: "请输入域名" },
              { pattern: /^[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/, message: "域名格式不正确" },
            ]}
          >
            <Input placeholder="example.com" />
          </Form.Item>

          <Form.Item name="display_name" label="显示名称">
            <Input placeholder="可选，用于辨识" />
          </Form.Item>

          <Form.Item name="zone_type" label="Zone 类型" initialValue="master">
            <Select>
              <Select.Option value="master">Master</Select.Option>
              <Select.Option value="slave">Slave</Select.Option>
              <Select.Option value="forward">Forward</Select.Option>
            </Select>
          </Form.Item>

          {/* Forward Zone 配置 */}
          <Form.Item
            noStyle
            shouldUpdate={(prev, cur) => prev.zone_type !== cur.zone_type}
          >
            {({ getFieldValue }) =>
              getFieldValue("zone_type") === "forward" ? (
                <>
                  <Form.Item
                    name="forwarders"
                    label="转发目标 IP"
                    rules={[
                      { required: true, message: "请输入至少一个转发目标 IP" },
                      {
                        validator(_, value: string) {
                          if (!value) return Promise.resolve();
                          const ips = value.split(",").map((s: string) => s.trim());
                          for (const ip of ips) {
                            if (!/^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(ip)) {
                              return Promise.reject(new Error(`"${ip}" 不是合法的 IP 地址`));
                            }
                          }
                          return Promise.resolve();
                        },
                      },
                    ]}
                    extra="多个 IP 用逗号分隔，如 8.8.8.8,1.1.1.1"
                  >
                    <Input placeholder="8.8.8.8,1.1.1.1" />
                  </Form.Item>
                  <Form.Item
                    name="forward_policy"
                    label="转发策略"
                    initialValue="only"
                    rules={[{ required: true }]}
                  >
                    <Select>
                      <Select.Option value="only">Only（仅转发，不递归）</Select.Option>
                      <Select.Option value="first">First（先转发，失败则递归）</Select.Option>
                    </Select>
                  </Form.Item>
                </>
              ) : (
                <>
                  <Form.Item
                    name="primary_ns"
                    label="主名称服务器"
                    rules={[{ required: true, message: "请输入主 NS" }]}
                  >
                    <Input placeholder="ns1.example.com" />
                  </Form.Item>

                  <Form.Item
                    name="admin_email"
                    label="管理员邮箱"
                    rules={[{ required: true, message: "请输入管理员邮箱" }]}
                  >
                    <Input placeholder="admin@example.com" />
                  </Form.Item>

                  <Form.Item name="default_ttl" label="默认 TTL（秒）" initialValue={3600}>
                    <InputNumber min={0} style={{ width: "100%" }} />
                  </Form.Item>
                </>
              )
            }
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default Zones;
