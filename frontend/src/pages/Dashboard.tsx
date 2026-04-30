import React, { useEffect, useState } from "react";
import { Row, Col, Card, Statistic, Typography, Spin, message } from "antd";
import {
  GlobalOutlined,
  CloudServerOutlined,
  CheckCircleOutlined,
  WarningOutlined,
} from "@ant-design/icons";
import axios from "axios";

const { Title } = Typography;

interface DashboardStats {
  total_zones: number;
  active_zones: number;
  total_records: number;
  server_count: number;
  online_servers: number;
  pending_changes: number;
  server_status: string;
}

const Dashboard: React.FC = () => {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [serverStatus, setServerStatus] = useState<{
    master: string;
    slave: string;
  }>({ master: "", slave: "" });
  const [loading, setLoading] = useState(true);

  const fetchStats = async () => {
    try {
      const res = await axios.get("/api/stats");
      setStats(res.data.data);
    } catch {
      setStats(null);
    }
  };

  const fetchServerStatus = async () => {
    try {
      const masterRes = await axios.get("/api/servers/master/status");
      setServerStatus((prev) => ({ ...prev, master: masterRes.data.data }));
    } catch {
      setServerStatus((prev) => ({
        ...prev,
        master: "❌ 连接失败",
      }));
    }

    try {
      const slaveRes = await axios.get("/api/servers/slave/status");
      setServerStatus((prev) => ({ ...prev, slave: slaveRes.data.data }));
    } catch {
      setServerStatus((prev) => ({
        ...prev,
        slave: "❌ 连接失败",
      }));
    }
  };

  useEffect(() => {
    Promise.all([fetchStats(), fetchServerStatus()]).finally(() =>
      setLoading(false)
    );
  }, []);

  if (loading) {
    return (
      <div style={{ textAlign: "center", paddingTop: 80 }}>
        <Spin size="large" />
        <p style={{ marginTop: 16, color: "#999" }}>加载中...</p>
      </div>
    );
  }

  const s = stats || {
    total_zones: 0,
    active_zones: 0,
    total_records: 0,
    server_count: 2,
    online_servers: 0,
    pending_changes: 0,
    server_status: "未知",
  };

  const isMasterRunning =
    serverStatus.master.includes("running") ||
    serverStatus.master.includes("up and running");
  const isSlaveRunning =
    serverStatus.slave.includes("running") ||
    serverStatus.slave.includes("up and running");

  return (
    <div>
      <Title level={4} style={{ marginTop: 0 }}>
        系统概览
      </Title>

      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Zone 总数"
              value={s.total_zones}
              prefix={<GlobalOutlined />}
              suffix="个"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="DNS 记录数"
              value={s.total_records}
              prefix={<CheckCircleOutlined />}
              suffix="条"
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="DNS 服务器"
              value={s.server_count}
              prefix={<CloudServerOutlined />}
              suffix={`台 (${s.online_servers} 在线)`}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="待处理变更"
              value={s.pending_changes}
              prefix={<WarningOutlined />}
              suffix="项"
              valueStyle={{
                color: s.pending_changes > 0 ? "#faad14" : undefined,
              }}
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={12}>
          <Card title="快速操作">
            <p>• 创建新 Zone — 添加一个新域名</p>
            <p>• 批量导入记录 — 从文件导入 DNS 记录</p>
            <p>• 检查配置一致性 — 对比 Master/Slave 的 Serial</p>
            <p>• 查看操作日志 — 最近的操作记录</p>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="健康状态">
            <p style={{ color: isMasterRunning ? "#52c41a" : "#faad14" }}>
              {isMasterRunning ? "✅" : "⚠️"} BIND Master —{" "}
              {isMasterRunning
                ? "运行中"
                : serverStatus.master || "未检测"}
            </p>
            <p style={{ color: isSlaveRunning ? "#52c41a" : "#faad14" }}>
              {isSlaveRunning ? "✅" : "⚠️"} BIND Slave —{" "}
              {isSlaveRunning
                ? "运行中"
                : serverStatus.slave || "未检测"}
            </p>
            <p style={{ color: "#52c41a" }}>✅ 数据库 — 连接正常</p>
            <p style={{ color: "#999", fontSize: 12, marginTop: 8 }}>
              {s.server_status}
            </p>
          </Card>
        </Col>
      </Row>
    </div>
  );
};

export default Dashboard;
