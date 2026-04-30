import React, { useEffect, useCallback } from "react";
import { Row, Col, Card, Typography, Tag, Descriptions, Button, Space, message } from "antd";
import { ReloadOutlined, SyncOutlined, CheckCircleOutlined, CloseCircleOutlined, LoadingOutlined } from "@ant-design/icons";
import axios from "axios";
import client from "../api/client";
import { canWrite } from "../utils/permission";

const { Title } = Typography;
const POLL_INTERVAL = 15000; // 15 秒自动刷新

const Servers: React.FC = () => {
  const [masterStatus, setMasterStatus] = React.useState<string>("检测中...");
  const [slaveStatus, setSlaveStatus] = React.useState<string>("检测中...");
  const [masterLoading, setMasterLoading] = React.useState<boolean>(true);
  const [slaveLoading, setSlaveLoading] = React.useState<boolean>(true);

  const checkMaster = useCallback(async () => {
    setMasterLoading(true);
    try {
      const res = await axios.get("/api/servers/master/status");
      setMasterStatus(res.data.data);
    } catch {
      setMasterStatus("❌ 连接失败");
    } finally {
      setMasterLoading(false);
    }
  }, []);

  const checkSlave = useCallback(async () => {
    setSlaveLoading(true);
    try {
      const res = await axios.get("/api/servers/slave/status");
      setSlaveStatus(res.data.data);
    } catch {
      setSlaveStatus("❌ 连接失败");
    } finally {
      setSlaveLoading(false);
    }
  }, []);

  // 页面加载时自动检测
  useEffect(() => {
    checkMaster();
    checkSlave();
  }, [checkMaster, checkSlave]);

  // 定时轮询
  useEffect(() => {
    const timer = setInterval(() => {
      checkMaster();
      checkSlave();
    }, POLL_INTERVAL);
    return () => clearInterval(timer);
  }, [checkMaster, checkSlave]);

  return (
    <div>
      <Title level={4} style={{ marginTop: 0 }}>
        DNS 服务器管理
      </Title>
      <p style={{ color: "#999", marginBottom: 16 }}>
        <SyncOutlined spin style={{ marginRight: 6 }} />
        每 {POLL_INTERVAL / 1000} 秒自动检测服务器状态
      </p>

      <Row gutter={16}>
        <Col span={12}>
          <Card
            title={
              <Space>
                <span>BIND Master</span>
                <Tag color="blue">172.20.0.2</Tag>
              </Space>
            }
            extra={
              <Button
                size="small"
                icon={<SyncOutlined />}
                onClick={checkMaster}
                loading={masterLoading}
              >
                刷新
              </Button>
            }
          >
            <Descriptions size="small" column={1}>
              <Descriptions.Item label="主机名">bind-master</Descriptions.Item>
              <Descriptions.Item label="SSH 端口">2222</Descriptions.Item>
              <Descriptions.Item label="SSH 用户">root</Descriptions.Item>
              <Descriptions.Item label="BIND 状态">
                {masterLoading ? (
                  <Tag icon={<LoadingOutlined />} color="processing">检测中</Tag>
                ) : masterStatus.includes("running") ? (
                  <Tag icon={<CheckCircleOutlined />} color="success">运行中</Tag>
                ) : (
                  <Tag icon={<CloseCircleOutlined />} color="error">未连接</Tag>
                )}
              </Descriptions.Item>
            </Descriptions>

            <div
              style={{
                marginTop: 12,
                padding: 8,
                background: "#f5f5f5",
                borderRadius: 4,
                fontSize: 12,
                fontFamily: "monospace",
                whiteSpace: "pre-wrap",
                maxHeight: 200,
                overflow: "auto",
              }}
            >
              {masterStatus}
            </div>
          </Card>
        </Col>

        <Col span={12}>
          <Card
            title={
              <Space>
                <span>BIND Slave</span>
                <Tag color="green">172.20.0.3</Tag>
              </Space>
            }
            extra={
              <Button
                size="small"
                icon={<SyncOutlined />}
                onClick={checkSlave}
                loading={slaveLoading}
              >
                刷新
              </Button>
            }
          >
            <Descriptions size="small" column={1}>
              <Descriptions.Item label="主机名">bind-slave</Descriptions.Item>
              <Descriptions.Item label="SSH 端口">2223</Descriptions.Item>
              <Descriptions.Item label="SSH 用户">root</Descriptions.Item>
              <Descriptions.Item label="BIND 状态">
                {slaveLoading ? (
                  <Tag icon={<LoadingOutlined />} color="processing">检测中</Tag>
                ) : slaveStatus.includes("running") ? (
                  <Tag icon={<CheckCircleOutlined />} color="success">运行中</Tag>
                ) : (
                  <Tag icon={<CloseCircleOutlined />} color="error">未连接</Tag>
                )}
              </Descriptions.Item>
            </Descriptions>

            <div
              style={{
                marginTop: 12,
                padding: 8,
                background: "#f5f5f5",
                borderRadius: 4,
                fontSize: 12,
                fontFamily: "monospace",
                whiteSpace: "pre-wrap",
                maxHeight: 200,
                overflow: "auto",
              }}
            >
              {slaveStatus}
            </div>
          </Card>
        </Col>
      </Row>

      {/* 操作面板 */}
      <Card title="批量操作" style={{ marginTop: 16 }}>
        <Space>
          {canWrite() && (
            <Button
              icon={<ReloadOutlined />}
              onClick={async () => {
                try {
                  await client.post("/servers/reload");
                  message.success("已触发全量 reload");
                } catch {
                  message.error("reload 失败");
                }
              }}
            >
              全量 Reload
            </Button>
          )}
        </Space>
      </Card>
    </div>
  );
};

export default Servers;
