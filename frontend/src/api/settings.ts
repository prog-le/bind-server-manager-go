import client from "./client";

export interface SystemSetting {
  id: number;
  key: string;
  value: string;
  label: string;
  updated_at: string;
}

export interface ServerConfig {
  host: string;
  port: number;
  user: string;
  password: string;
  zone_dir?: string;
  named_conf_path?: string;
}

export interface AuditLog {
  id: number;
  operator: string;
  action: string;
  target_type: string;
  target_name: string;
  detail?: string;
  status: string;
  created_at: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}

/** 获取所有系统设置 */
export async function getSettings(): Promise<SystemSetting[]> {
  const res = await client.get("/settings");
  return res.data.data;
}

/** 更新设置 */
export async function updateSetting(key: string, value: string): Promise<void> {
  await client.put(`/settings/${key}`, { value });
}

/** 获取审计日志 */
export async function getAuditLogs(params?: {
  page?: number;
  page_size?: number;
}): Promise<PaginatedResponse<AuditLog>> {
  const res = await client.get("/audit-logs", { params });
  return res.data;
}

/** 修改当前用户密码 */
export async function changePassword(
  oldPassword: string,
  newPassword: string
): Promise<void> {
  await client.put("/auth/password", {
    old_password: oldPassword,
    new_password: newPassword,
  });
}
