import { getJson, postJson, putJson, deleteJson, type ApiResult } from '../http/client';
import { z } from 'zod';

export interface MenuQuery {
  search: string;
  page: number;
  pageSize: number;
}

export interface MenuListItem {
  id: number;
  name: string;
  url: string;
  parent_id: number | null;
  guard_name: string;
  sort_order: number;
  icon: string | null;
}

export interface MenuPage {
  data: MenuListItem[];
  total: number;
}

export interface MenuInput {
  name: string;
  url: string;
  parent_id: number | null;
  guard_name: string;
  sort_order: number;
  icon: string | null;
}

const apiMenuSchema = z.object({
  id: z.number(),
  name: z.string(),
  order: z.number(),
  uri: z.string(),
  parent_id: z.number(),
  application_id: z.number(),
  active: z.boolean(),
  permission: z.string().nullable(),
  icon: z.string().nullable(),
});

const listSchema = z.object({ data: z.array(apiMenuSchema).nullable() });

function toMenuItem(menu: z.infer<typeof apiMenuSchema>): MenuListItem {
  return {
    id: menu.id,
    name: menu.name,
    url: menu.uri,
    parent_id: menu.parent_id || null,
    guard_name: 'web',
    sort_order: menu.order,
    icon: menu.icon,
  };
}

function toApiBody(menu: MenuInput) {
  return {
    name: menu.name,
    uri: menu.url,
    order: menu.sort_order,
    parent_id: menu.parent_id,
    icon: menu.icon,
  };
}

export async function menuApiList(q: MenuQuery): Promise<ApiResult<MenuPage>> {
  const result = await getJson(`/menus`, listSchema);
  if (!result.ok) return result;
  const term = q.search.trim().toLowerCase();
  const filtered = (result.data.data ?? [])
    .map(toMenuItem)
    .filter((item) => !term || item.name.toLowerCase().includes(term) || item.url.toLowerCase().includes(term));
  const start = (q.page - 1) * q.pageSize;
  return { ok: true, data: { data: filtered.slice(start, start + q.pageSize), total: filtered.length } };
}

export async function menuApiCreate(menu: MenuInput): Promise<ApiResult<MenuListItem>> {
  const result = await postJson(`/menus`, toApiBody(menu), apiMenuSchema);
  if (!result.ok) return result;
  return { ok: true, data: toMenuItem(result.data) };
}

export async function menuApiUpdate(id: string, menu: MenuInput): Promise<ApiResult<MenuListItem>> {
  const result = await putJson(`/menus/${id}`, toApiBody(menu), apiMenuSchema);
  if (!result.ok) return result;
  return { ok: true, data: toMenuItem(result.data) };
}

export async function menuApiDelete(id: string): Promise<ApiResult<void>> {
  return deleteJson(`/menus/${id}`, z.void());
}

export function useMenuApi() {
  return {
    listMenus: menuApiList,
    createMenu: menuApiCreate,
    updateMenu: menuApiUpdate,
    deleteMenu: menuApiDelete,
  };
}
