import React, { useEffect, useState } from "react";
import { Typography, Table, Tag, Space } from "antd";
import type { ColumnsType } from "antd/es/table";
import { getAuditLogs, AuditLog } from "../api/settings";

const { Title } = Typography;

const actionLabels: Record<string, string> = {
  create: "创建",
  update: "更新",
  delete: "删除",
  reload: "重新加载",
  validate: "验证配置",
  login: "登录",
};

const actionColors: Record<string, string> = {
  create: "green",
  update: "blue",
  delete: "red",
  reload: "orange",
  validate: "cyan",
  login: "default",
};

const AuditLogPage: React.FC = () => {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);

  const fetchLogs = async (p: number = 1) => {
    setLoading(true);
    try {
      const res = await getAuditLogs({ page: p, page_size: 20 });
      setLogs(res.data);
      setTotal(res.total);
      setPage(res.page);
    } catch {
      // 权限不足时静默处理
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLogs();
  }, []);

  const columns: ColumnsType<AuditLog> = [
    {
      title: "时间",
      dataIndex: "created_at",
      key: "created_at",
      width: 180,
      render: (t: string) => new Date(t).toLocaleString("zh-CN"),
    },
    {
      title: "操作人",
      dataIndex: "operator",
      key: "operator",
      width: 120,
    },
    {
      title: "操作类型",
      dataIndex: "action",
      key: "action",
      width: 110,
      render: (action: string) => (
        <Tag color={actionColors[action]}>{actionLabels[action] || action}</Tag>
      ),
    },
    {
      title: "目标类型",
      dataIndex: "target_type",
      key: "target_type",
      width: 100,
    },
    {
      title: "目标",
      dataIndex: "target_name",
      key: "target_name",
      ellipsis: true,
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 80,
      render: (status: string) => (
        <Tag color={status === "success" ? "green" : "red"}>
          {status === "success" ? "成功" : "失败"}
        </Tag>
      ),
    },
  ];

  return (
    <div>
      <Title level={4} style={{ marginTop: 0 }}>
        审计日志
      </Title>
      <Table
        columns={columns}
        dataSource={logs}
        rowKey="id"
        loading={loading}
        pagination={{
          current: page,
          pageSize: 20,
          total,
          onChange: fetchLogs,
          showTotal: (t) => `共 ${t} 条`,
        }}
        size="small"
      />
    </div>
  );
};

export default AuditLogPage;
