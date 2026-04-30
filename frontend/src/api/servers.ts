import client from "./client";

export interface ServerConfigRequest {
  host: string;
  port: number;
  user: string;
  password: string;
  zone_dir: string;
  named_conf_path: string;
}

/** 更新 Master 服务器配置 */
export async function updateMasterServer(data: ServerConfigRequest): Promise<void> {
  await client.put("/servers/master", data);
}

/** 更新 Slave 服务器配置 */
export async function updateSlaveServer(data: ServerConfigRequest): Promise<void> {
  await client.put("/servers/slave", data);
}
