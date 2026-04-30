/** 获取当前用户角色 */
export function getRole(): string {
  return localStorage.getItem("role") || "";
}

/** 判断是否有写入权限 */
export function canWrite(): boolean {
  const role = getRole();
  return role === "super_admin" || role === "ops_admin";
}

/** 判断是否为超级管理员 */
export function isSuperAdmin(): boolean {
  return getRole() === "super_admin";
}

/** 判断是否为审计管理员 */
export function isAuditAdmin(): boolean {
  return getRole() === "audit_admin";
}

/** 判断是否为运维管理员 */
export function isOpsAdmin(): boolean {
  return getRole() === "ops_admin";
}

/** 角色显示名 */
export const roleLabels: Record<string, string> = {
  super_admin: "超级管理员",
  ops_admin: "运维管理员",
  audit_admin: "审计管理员",
};

/** 角色颜色 */
export const roleColors: Record<string, string> = {
  super_admin: "red",
  ops_admin: "blue",
  audit_admin: "green",
};
