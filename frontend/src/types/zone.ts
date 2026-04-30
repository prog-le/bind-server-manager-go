/** Zone 状态 */
export type ZoneStatus = "active" | "inactive" | "error";

/** Zone 类型 */
export type ZoneType = "master" | "slave" | "forward" | "hint";

/** Zone 模型 */
export interface Zone {
  id: number;
  name: string;
  display_name: string;
  zone_type: ZoneType;
  status: ZoneStatus;
  serial_number: number;

  primary_ns: string;
  admin_email: string;
  refresh: number;
  retry: number;
  expire: number;
  default_ttl: number;

  zone_file_path: string;
  records?: Record[];
  forwarders: string;
  forward_policy: string;
  created_at: string;
  updated_at: string;
}

/** DNS 记录类型 */
export type RecordType =
  | "A"
  | "AAAA"
  | "CNAME"
  | "MX"
  | "TXT"
  | "NS"
  | "SRV"
  | "PTR"
  | "CAA";

/** DNS 记录模型 */
export interface Record {
  id: number;
  zone_id: number;
  view_id?: number;

  name: string;
  type: RecordType;
  value: string;
  ttl: number;
  priority: number;

  disabled: boolean;
  comment: string;
  sort_order: number;

  created_at: string;
  updated_at: string;
}

/** 分页响应 */
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}
