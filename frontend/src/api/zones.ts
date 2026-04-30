import client from "./client";
import type { Zone, PaginatedResponse } from "../types/zone";
import type { Record as DNSRecord } from "../types/zone";

/** 获取 Zone 列表 */
export async function listZones(params?: {
  page?: number;
  page_size?: number;
  status?: string;
}): Promise<PaginatedResponse<Zone>> {
  const res = await client.get("/zones", { params });
  return res.data;
}

/** 获取 Zone 详情 */
export async function getZone(id: number): Promise<Zone> {
  const res = await client.get(`/zones/${id}`);
  return res.data.data;
}

/** 创建 Zone */
export async function createZone(data: Partial<Zone>): Promise<Zone> {
  const res = await client.post("/zones", data);
  return res.data.data;
}

/** 删除 Zone */
export async function deleteZone(id: number): Promise<void> {
  await client.delete(`/zones/${id}`);
}

/** 重新加载 Zone */
export async function reloadZone(id: number): Promise<void> {
  await client.post(`/zones/${id}/reload`);
}

/** 获取 Zone 健康状态 */
export async function getZoneHealth(id: number): Promise<{ [key: string]: string }> {
  const res = await client.get(`/zones/${id}/health`);
  return res.data.data;
}

/** 验证 Zone 配置一致性 */
export async function validateZone(id: number): Promise<ZoneValidationResult> {
  const res = await client.get(`/zones/${id}/validate`);
  return res.data.data;
}

export interface ZoneValidationError {
  field: string;
  message: string;
}

export interface ZoneValidationResult {
  passed: boolean;
  errors: ZoneValidationError[];
  warnings: string[];
}

/** 获取某个 Zone 下的 DNS 记录 */
export async function listRecords(
  zoneId: number,
  type?: string
): Promise<DNSRecord[]> {
  const res = await client.get(`/zones/${zoneId}/records`, {
    params: { type },
  });
  return res.data.data;
}

/** 创建 DNS 记录 */
export async function createRecord(
  zoneId: number,
  data: Partial<DNSRecord>
): Promise<DNSRecord> {
  const res = await client.post(`/zones/${zoneId}/records`, data);
  return res.data.data;
}

/** 更新 DNS 记录 */
export async function updateRecord(
  id: number,
  data: Partial<DNSRecord>
): Promise<DNSRecord> {
  const res = await client.put(`/records/${id}`, data);
  return res.data.data;
}

/** 删除 DNS 记录 */
export async function deleteRecord(id: number): Promise<void> {
  await client.delete(`/records/${id}`);
}
