import client from "./client";

export interface User {
  id: number;
  username: string;
  email: string;
  role: string;
  is_active: boolean;
  last_login_at: string | null;
  created_at: string;
}

export interface CreateUserRequest {
  username: string;
  password: string;
  email?: string;
  role: string;
}

export interface UpdateUserRequest {
  email?: string;
  role?: string;
  is_active?: boolean;
}

/** 获取用户列表 */
export async function listUsers(): Promise<User[]> {
  const res = await client.get("/users");
  return res.data.data;
}

/** 创建用户 */
export async function createUser(data: CreateUserRequest): Promise<User> {
  const res = await client.post("/users", data);
  return res.data.data;
}

/** 更新用户 */
export async function updateUser(id: number, data: UpdateUserRequest): Promise<User> {
  const res = await client.put(`/users/${id}`, data);
  return res.data.data;
}

/** 删除用户 */
export async function deleteUser(id: number): Promise<void> {
  await client.delete(`/users/${id}`);
}
