import { getJson, postJson, putJson, deleteJson, type ApiResult } from '../http/client';
import { z } from 'zod';
import type { PermissionListItem, PermissionPage } from '../types/employee';

export interface PermissionQuery {
  search: string;
  page: number;
  pageSize: number;
}

const namedSchema = z.object({
  id: z.number(),
  name: z.string(),
  guard_name: z.string(),
});

const listSchema = z.object({ data: z.array(namedSchema).nullable() });

export async function permissionApiList(q: PermissionQuery): Promise<ApiResult<PermissionPage>> {
  const result = await getJson(`/permissions`, listSchema);
  if (!result.ok) return result;
  const term = q.search.trim().toLowerCase();
  const filtered = (result.data.data ?? []).filter((item) =>
    !term || item.name.toLowerCase().includes(term) || item.guard_name.toLowerCase().includes(term),
  );
  const start = (q.page - 1) * q.pageSize;
  return { ok: true, data: { data: filtered.slice(start, start + q.pageSize), total: filtered.length } };
}

export async function permissionApiCreate(permission: { name: string; guard_name: string }): Promise<ApiResult<PermissionListItem>> {
  return postJson(`/permissions`, permission, namedSchema);
}

export async function permissionApiUpdate(id: string, permission: { name: string; guard_name: string }): Promise<ApiResult<PermissionListItem>> {
  return putJson(`/permissions/${id}`, permission, namedSchema);
}

export async function permissionApiDelete(id: string): Promise<ApiResult<void>> {
  return deleteJson(`/permissions/${id}`, z.void());
}

export function usePermissionApi() {
  return {
    listPermissions: permissionApiList,
    createPermission: permissionApiCreate,
    updatePermission: permissionApiUpdate,
    deletePermission: permissionApiDelete,
  };
}
