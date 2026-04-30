import React, { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import {
  Typography,
  Descriptions,
  Table,
  Button,
  Tag,
  Space,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  message,
  Card,
  Row,
  Col,
  Popconfirm,
  Divider,
} from "antd";
import { PlusOutlined, ReloadOutlined, ArrowLeftOutlined, CheckCircleOutlined, CloseCircleOutlined, WarningOutlined } from "@ant-design/icons";
import type { ColumnsType } from "antd/es/table";
import { canWrite } from "../utils/permission";

import { getZone, listRecords, createRecord, updateRecord, deleteRecord, reloadZone, validateZone } from "../api/zones";
import type { Zone, RecordType } from "../types/zone";
import type { Record as DNSRecord } from "../types/zone";
import type { ZoneValidationResult } from "../api/zones";

const { Title } = Typography;

const recordTypeColors: Record<string, string> = {
  A: "blue",
  AAAA: "blue",
  CNAME: "purple",
  MX: "orange",
  TXT: "green",
  NS: "cyan",
  SRV: "geekblue",
  PTR: "magenta",
  CAA: "gold",
};

const RECORD_TYPES: RecordType[] = [
  "A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "PTR", "CAA",
];

/** 客户端侧记录值格式校验 */
function validateRecordValue(type: string, value: string): string | undefined {
  if (!value) return undefined;
  switch (type) {
    case "A": {
      const parts = value.split(".");
      if (parts.length !== 4 || parts.some((p) => isNaN(Number(p)) || Number(p) < 0 || Number(p) > 255))
        return "请输入合法的 IPv4 地址（如 192.168.1.1）";
      return undefined;
    }
    case "AAAA": {
      if (!/^[0-9a-f:]+$/i.test(value) || value.split(":").length < 3)
        return "请输入合法的 IPv6 地址（如 2001:db8::1）";
      return undefined;
    }
    case "CNAME":
    case "NS":
      if (!/^[a-zA-Z0-9.-]+(\.[a-zA-Z]{2,})\.?$/.test(value))
        return "请输入合法域名";
      return undefined;
    case "MX":
      if (!/^[a-zA-Z0-9.-]+(\.[a-zA-Z]{2,})\.?$/.test(value))
        return "请输入邮件服务器域名（如 mail.example.com）";
      return undefined;
    case "SRV":
      if (!/^[a-zA-Z0-9.-]+(\.[a-zA-Z]{2,})\.?$/.test(value))
        return "请输入目标域名（如 svc.example.com）";
      return undefined;
    case "TXT":
      if (value.length > 255) return "TXT 记录值不能超过 255 个字符";
      return undefined;
    case "CAA":
      if (!/^\d+\s+(issue|issuewild|iodef)\s/.test(value))
        return 'CAA 格式: <flags> <issue|issuewild|iodef> <value>';
      return undefined;
    default:
      return undefined;
  }
}

const ZoneDetail: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [zone, setZone] = useState<Zone | null>(null);
  const [records, setRecords] = useState<DNSRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingRecord, setEditingRecord] = useState<DNSRecord | null>(null);
  const [validationResult, setValidationResult] = useState<ZoneValidationResult | null>(null);
  const [validating, setValidating] = useState(false);
  const [validationOpen, setValidationOpen] = useState(false);
  const [form] = Form.useForm();

  const fetchData = async () => {
    if (!id) return;
    setLoading(true);
    try {
      const [z, recs] = await Promise.all([
        getZone(Number(id)),
        listRecords(Number(id)),
      ]);
      setZone(z);
      setRecords(recs);
    } catch {
      message.error("获取 Zone 详情失败");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [id]);

  const handleCreateRecord = async () => {
    try {
      const values = await form.validateFields();
      if (editingRecord) {
        await updateRecord(editingRecord.id, values);
        message.success("记录已更新");
      } else {
        await createRecord(Number(id), values);
        message.success("记录创建成功");
      }
      setModalOpen(false);
      setEditingRecord(null);
      form.resetFields();
      fetchData();
    } catch (err: any) {
      if (err.response) {
        message.error(err.response.data?.detail || "操作失败");
      }
    }
  };

  const handleDeleteRecord = async (recordId: number) => {
    try {
      await deleteRecord(recordId);
      message.success("记录已删除");
      fetchData();
    } catch {
      message.error("删除失败");
    }
  };

  const handleValidate = async () => {
    if (!id) return;
    setValidating(true);
    try {
      const result = await validateZone(Number(id));
      setValidationResult(result);
      setValidationOpen(true);
      if (result.passed) {
        message.success("Zone 配置检查通过");
      } else {
        message.warning(`发现 ${result.errors.length} 个配置问题`);
      }
    } catch {
      message.error("校验请求失败");
    } finally {
      setValidating(false);
    }
  };

  const handleReload = async () => {
    if (!zone) return;
    try {
      await reloadZone(zone.id);
      message.success("Zone 已重新加载");
    } catch (err: any) {
      message.error(err.response?.data?.detail || "reload 失败");
    }
  };

  const openEditModal = (record: DNSRecord) => {
    setEditingRecord(record);
    form.setFieldsValue(record);
    setModalOpen(true);
  };

  const openCreateModal = () => {
    setEditingRecord(null);
    form.resetFields();
    setModalOpen(true);
  };

  const recordColumns: ColumnsType<DNSRecord> = [
    {
      title: "名称",
      dataIndex: "name",
      key: "name",
      width: 150,
      render: (name: string) => name || "@",
    },
    {
      title: "类型",
      dataIndex: "type",
      key: "type",
      width: 90,
      render: (type: string) => (
        <Tag color={recordTypeColors[type] || "default"}>{type}</Tag>
      ),
    },
    {
      title: "值",
      dataIndex: "value",
      key: "value",
      ellipsis: true,
    },
    {
      title: "TTL",
      dataIndex: "ttl",
      key: "ttl",
      width: 80,
      render: (ttl: number) => (ttl > 0 ? `${ttl}s` : "-"),
    },
    {
      title: "优先级",
      dataIndex: "priority",
      key: "priority",
      width: 80,
      render: (p: number) => (p > 0 ? p : "-"),
    },
    {
      title: "备注",
      dataIndex: "comment",
      key: "comment",
      ellipsis: true,
    },
    {
      title: "操作",
      key: "actions",
      width: 140,
      render: (_: any, record: DNSRecord) => (
        <Space>
          <Button size="small" onClick={() => openEditModal(record)}>
            编辑
          </Button>
          <Popconfirm
            title="确认删除此记录？"
            onConfirm={() => handleDeleteRecord(record.id)}
          >
            <Button size="small" danger>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  if (!zone) {
    return <div>加载中...</div>;
  }

  return (
    <div>
      <Button
        type="link"
        icon={<ArrowLeftOutlined />}
        onClick={() => navigate("/zones")}
        style={{ padding: 0, marginBottom: 16 }}
      >
        返回 Zone 列表
      </Button>

      <Row gutter={16}>
        <Col span={16}>
          <Title level={4} style={{ marginTop: 0 }}>
            {zone.name}
          </Title>
        </Col>
        <Col span={8} style={{ textAlign: "right" }}>
          {zone.zone_type === "forward" ? (
            <Space>
              <Button icon={<ReloadOutlined />} onClick={handleReload}>
                重新加载
              </Button>
            </Space>
          ) : (
            <Space>
              <Button icon={<ReloadOutlined />} onClick={handleReload}>
                重新加载
              </Button>
              <Button
                icon={<CheckCircleOutlined />}
                onClick={handleValidate}
                loading={validating}
              >
                验证配置
              </Button>
              <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>
                添加记录
              </Button>
            </Space>
          )}
        </Col>
      </Row>

      {/* Zone 基本信息 */}
      <Card size="small" style={{ marginBottom: 16 }}>
        {zone.zone_type === "forward" ? (
          <Descriptions size="small" column={2}>
            <Descriptions.Item label="状态">
              <Tag color={zone.status === "active" ? "green" : "default"}>
                {zone.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="类型">
              <Tag color="purple">Forward</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="转发策略">
              <Tag color={zone.forward_policy === "only" ? "orange" : "blue"}>
                {zone.forward_policy === "only" ? "Only（仅转发）" : "First（先转发后递归）"}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="转发目标 IP">
              {zone.forwarders || "-"}
            </Descriptions.Item>
          </Descriptions>
        ) : (
          <Descriptions size="small" column={4}>
            <Descriptions.Item label="状态">
              <Tag color={zone.status === "active" ? "green" : "default"}>
                {zone.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="类型">{zone.zone_type}</Descriptions.Item>
            <Descriptions.Item label="Serial">{zone.serial_number}</Descriptions.Item>
            <Descriptions.Item label="默认 TTL">{zone.default_ttl}s</Descriptions.Item>
            <Descriptions.Item label="主 NS">{zone.primary_ns || "-"}</Descriptions.Item>
            <Descriptions.Item label="管理员">{zone.admin_email || "-"}</Descriptions.Item>
            <Descriptions.Item label="刷新">{zone.refresh}s</Descriptions.Item>
            <Descriptions.Item label="重试">{zone.retry}s</Descriptions.Item>
          </Descriptions>
        )}
      </Card>

      {/* DNS 记录列表（Forward Zone 没有区文件，不显示记录） */}
      {zone.zone_type !== "forward" && (
        <>
          <Title level={5}>DNS 记录</Title>
          <Table
            columns={recordColumns}
            dataSource={records}
            rowKey="id"
            loading={loading}
            pagination={false}
            size="small"
          />
        </>
      )}

      {/* 校验结果弹窗 */}
      <Modal
        title="Zone 配置检查"
        open={validationOpen}
        onCancel={() => setValidationOpen(false)}
        footer={
          <Button onClick={() => setValidationOpen(false)}>关闭</Button>
        }
      >
        {validationResult && (
          <div>
            {validationResult.passed ? (
              <div style={{ textAlign: "center", padding: "24px 0" }}>
                <CheckCircleOutlined style={{ fontSize: 48, color: "#52c41a" }} />
                <p style={{ marginTop: 16, fontSize: 16 }}>配置检查通过</p>
              </div>
            ) : (
              <div>
                <div style={{ textAlign: "center", padding: "16px 0" }}>
                  <CloseCircleOutlined style={{ fontSize: 48, color: "#ff4d4f" }} />
                  <p style={{ marginTop: 16, fontSize: 16 }}>
                    发现 {validationResult.errors.length} 个问题
                  </p>
                </div>
                {validationResult.errors.map((err, idx) => (
                  <Card
                    key={idx}
                    size="small"
                    style={{ marginBottom: 8, borderLeft: "3px solid #ff4d4f" }}
                  >
                    <p style={{ margin: 0, color: "#ff4d4f" }}>{err.message}</p>
                  </Card>
                ))}
                {validationResult.warnings?.length > 0 && (
                  <>
                    <Divider />
                    <p style={{ color: "#999" }}>警告（{validationResult.warnings?.length ?? 0} 条）</p>
                    {validationResult.warnings.map((w, idx) => (
                      <Card
                        key={`w-${idx}`}
                        size="small"
                        style={{ marginBottom: 8, borderLeft: "3px solid #faad14" }}
                      >
                        <p style={{ margin: 0 }}>
                          <WarningOutlined style={{ color: "#faad14", marginRight: 4 }} />
                          {w}
                        </p>
                      </Card>
                    ))}
                  </>
                )}
              </div>
            )}
          </div>
        )}
      </Modal>

      {/* 新增/编辑记录弹窗 */}
      <Modal
        title={editingRecord ? "编辑记录" : "添加记录"}
        open={modalOpen}
        onOk={handleCreateRecord}
        onCancel={() => {
          setModalOpen(false);
          setEditingRecord(null);
          form.resetFields();
        }}
        okText="保存"
        cancelText="取消"
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="名称"
            rules={[{ required: true, message: "请输入记录名称" }]}
          >
            <Input placeholder="@, www, mail, ..." />
          </Form.Item>

          <Form.Item
            name="type"
            label="记录类型"
            rules={[{ required: true, message: "请选择记录类型" }]}
          >
            <Select>
              {RECORD_TYPES.map((t) => (
                <Select.Option key={t} value={t}>
                  {t}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item
            name="value"
            label="记录值"
            dependencies={["type"]}
            rules={[
              { required: true, message: "请输入记录值" },
              ({ getFieldValue }: any) => ({
                validator(_: any, value: string) {
                  const type = getFieldValue("type");
                  if (!type || !value) return Promise.resolve();
                  const err = validateRecordValue(type, value);
                  return err ? Promise.reject(new Error(err)) : Promise.resolve();
                },
              }),
            ]}
          >
            <Input placeholder="IP 地址 / 域名 / 文本" />
          </Form.Item>

          <Form.Item name="ttl" label="TTL（秒，0 表示继承 Zone 默认值）" initialValue={0}>
            <InputNumber min={0} style={{ width: "100%" }} />
          </Form.Item>

          <Form.Item
            name="priority"
            label="优先级"
            initialValue={0}
            dependencies={["type"]}
            rules={[
              ({ getFieldValue }: any) => ({
                validator(_: any, value: number) {
                  const type = getFieldValue("type");
                  if (type === "MX" || type === "SRV") {
                    if (value == null || value < 1) {
                      return Promise.reject(new Error("优先级必须 ≥ 1"));
                    }
                  }
                  return Promise.resolve();
                },
              }),
            ]}
          >
            <InputNumber min={0} style={{ width: "100%" }} placeholder="MX/SRV 类型必须填写" />
          </Form.Item>

          <Form.Item name="comment" label="备注">
            <Input.TextArea rows={2} placeholder="可选，用于运维备注" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default ZoneDetail;
