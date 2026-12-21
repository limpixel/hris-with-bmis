import { z } from 'zod';
import { deleteJson, getJson, postJson, type ApiResult } from '../http/client';

export interface UserRoleMapping {
  role_id: number;
  role_name: string;
  model_type: string;
  model_id: number;
}

export interface RolePermissionMapping {
  permission_id: number;
  permission_name: string;
  role_id: number;
  role_name: string;
}

const userRoleSchema = z.object({
  role_id: z.number(),
  role_name: z.string(),
  model_type: z.string(),
  model_id: z.number(),
});

const rolePermissionSchema = z.object({
  permission_id: z.number(),
  permission_name: z.string(),
  role_id: z.number(),
  role_name: z.string(),
});

const userRoleListSchema = z.object({ data: z.array(userRoleSchema).nullable() });
const rolePermissionListSchema = z.object({ data: z.array(rolePermissionSchema).nullable() });
const mutationSchema = z.object({ message: z.string() });

export async function listUserRoles(userId: number): Promise<ApiResult<UserRoleMapping[]>> {
  const result = await getJson(`/users/${userId}/roles`, userRoleListSchema);
  if (!result.ok) return result;
  return { ok: true, data: result.data.data ?? [] };
}

export async function assignUserRole(userId: number, roleId: number): Promise<ApiResult<void>> {
  const result = await postJson(`/users/${userId}/roles`, { role_id: roleId }, mutationSchema);
  if (!result.ok) return result;
  return { ok: true, data: undefined };
}

export async function removeUserRole(userId: number, roleId: number): Promise<ApiResult<void>> {
  const result = await deleteJson(`/users/${userId}/roles/${roleId}`, mutationSchema);
  if (!result.ok) return result;
  return { ok: true, data: undefined };
}

export async function listRolePermissions(roleId: number): Promise<ApiResult<RolePermissionMapping[]>> {
  const result = await getJson(`/roles/${roleId}/permissions`, rolePermissionListSchema);
  if (!result.ok) return result;
  return { ok: true, data: result.data.data ?? [] };
}

export async function assignRolePermission(roleId: number, permissionId: number): Promise<ApiResult<void>> {
  const result = await postJson(`/roles/${roleId}/permissions`, { permission_id: permissionId }, mutationSchema);
  if (!result.ok) return result;
  return { ok: true, data: undefined };
}

export async function removeRolePermission(roleId: number, permissionId: number): Promise<ApiResult<void>> {
  const result = await deleteJson(`/roles/${roleId}/permissions/${permissionId}`, mutationSchema);
  if (!result.ok) return result;
  return { ok: true, data: undefined };
}
