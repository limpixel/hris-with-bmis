import { getJson, postJson, putJson, deleteJson, type ApiResult } from '../http/client';
import { z } from 'zod';
import type { RoleListItem, RolePage } from '../types/employee';

export interface RoleQuery {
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

export async function roleApiList(q: RoleQuery): Promise<ApiResult<RolePage>> {
  const result = await getJson(`/roles`, listSchema);
  if (!result.ok) return result;
  const term = q.search.trim().toLowerCase();
  const filtered = (result.data.data ?? []).filter((item) =>
    !term || item.name.toLowerCase().includes(term) || item.guard_name.toLowerCase().includes(term),
  );
  const start = (q.page - 1) * q.pageSize;
  return { ok: true, data: { data: filtered.slice(start, start + q.pageSize), total: filtered.length } };
}

export async function roleApiCreate(role: { name: string; guard_name: string }): Promise<ApiResult<RoleListItem>> {
  return postJson(`/roles`, role, namedSchema);
}

export async function roleApiUpdate(id: string, role: { name: string; guard_name: string }): Promise<ApiResult<RoleListItem>> {
  return putJson(`/roles/${id}`, role, namedSchema);
}

export async function roleApiDelete(id: string): Promise<ApiResult<void>> {
  return deleteJson(`/roles/${id}`, z.void());
}

export function useRoleApi() {
  return {
    listRoles: roleApiList,
    createRole: roleApiCreate,
    updateRole: roleApiUpdate,
    deleteRole: roleApiDelete,
  };
}
