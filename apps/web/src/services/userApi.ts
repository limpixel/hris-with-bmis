import { getJson, postJson, putJson, deleteJson, type ApiResult } from '../http/client';
import { z } from 'zod';
import type { User, UserListItem, UserPage, UserReferences } from '../types/employee';

export interface UserQuery {
  search: string;
  status?: string;
  page: number;
  pageSize: number;
}

const apiUserSchema = z.object({
  id_user: z.number(),
  username: z.string(),
  email: z.string().nullable(),
  status: z.number(),
  id_identitas: z.string().optional().default(''),
  id_user_group: z.number().optional().default(0),
});

function toListItem(user: z.infer<typeof apiUserSchema>): UserListItem {
  return {
    id_user: user.id_user,
    username: user.username,
    email: user.email,
    status: user.status,
    id_identitas: user.id_identitas,
    id_user_group: user.id_user_group,
  };
}

export async function userApiList(q: UserQuery): Promise<ApiResult<UserPage>> {
  const params = new URLSearchParams({ search: q.search ?? '' });
  if (q.status !== undefined && q.status !== '') params.set('status', q.status);
  const result = await getJson(`/users?${params.toString()}`, z.array(apiUserSchema));
  if (!result.ok) return result;
  const all = result.data.map(toListItem);
  const start = (q.page - 1) * q.pageSize;
  return {
    ok: true,
    data: {
      data: all.slice(start, start + q.pageSize),
      total: all.length,
    },
  };
}

export async function userApiGetReferences(): Promise<ApiResult<UserReferences>> {
  return {
    ok: true,
    data: {
      statuses: [
        { id: '1', name: 'Aktif' },
        { id: '0', name: 'Non-aktif' },
      ],
    },
  };
}

export async function userApiGetById(id: string): Promise<ApiResult<User>> {
  const result = await getJson(`/users/${id}`, apiUserSchema);
  if (!result.ok) return result;
  return { ok: true, data: toListItem(result.data) as User };
}

function userBody(user: Omit<User, 'id_user'>) {
  const body: Record<string, unknown> = {
    username: user.username,
    email: user.email,
    status: user.status,
    id_identitas: user.id_identitas,
  };
  if (user.passwd) body.passwd = user.passwd;
  if (user.id_user_group) body.id_user_group = user.id_user_group;
  return body;
}

export async function userApiCreate(user: Omit<User, 'id_user'>): Promise<ApiResult<User>> {
  const result = await postJson(`/users`, userBody(user), apiUserSchema);
  if (!result.ok) return result;
  return { ok: true, data: toListItem(result.data) as User };
}

export async function userApiUpdate(id: string, user: Omit<User, 'id_user'>): Promise<ApiResult<User>> {
  const result = await putJson(`/users/${id}`, userBody(user), apiUserSchema);
  if (!result.ok) return result;
  return { ok: true, data: toListItem(result.data) as User };
}

export async function userApiDelete(id: string): Promise<ApiResult<void>> {
  return deleteJson(`/users/${id}`, z.void());
}

export function useUserApi() {
  return {
    listUsers: userApiList,
    getUserReferences: userApiGetReferences,
    getUserById: userApiGetById,
    createUser: userApiCreate,
    updateUser: userApiUpdate,
    deleteUser: userApiDelete,
  };
}
