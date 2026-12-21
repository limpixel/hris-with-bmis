import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  assignRolePermission,
  assignUserRole,
  listRolePermissions,
  listUserRoles,
  removeRolePermission,
  removeUserRole,
} from '../accessApi';
import { clearToken } from '../session';

const okJson = (body: unknown) => new Response(JSON.stringify(body), { status: 200 });

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('accessApi user roles', () => {
  it('lists, assigns, and removes user roles', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        okJson({
          data: [{ role_id: 1, role_name: 'admin', model_type: 'tbl_user', model_id: 7 }],
        }),
      )
      .mockResolvedValueOnce(okJson({ message: 'Role assigned to user successfully' }))
      .mockResolvedValueOnce(okJson({ message: 'Role removed from user successfully' }));
    vi.stubGlobal('fetch', fetchMock);

    const listed = await listUserRoles(7);
    expect(listed).toEqual({
      ok: true,
      data: [{ role_id: 1, role_name: 'admin', model_type: 'tbl_user', model_id: 7 }],
    });

    expect(await assignUserRole(7, 2)).toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/users/7/roles',
      expect.objectContaining({ method: 'POST', body: JSON.stringify({ role_id: 2 }) }),
    );

    expect(await removeUserRole(7, 2)).toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/users/7/roles/2',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('treats a null role list as empty', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(okJson({ data: null })));

    expect(await listUserRoles(7)).toEqual({ ok: true, data: [] });
  });
});

describe('accessApi role permissions', () => {
  it('lists, assigns, and removes role permissions', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        okJson({
          data: [
            { permission_id: 3, permission_name: 'payroll.view', role_id: 1, role_name: 'admin' },
          ],
        }),
      )
      .mockResolvedValueOnce(okJson({ message: 'Permission assigned to role successfully' }))
      .mockResolvedValueOnce(okJson({ message: 'Permission removed from role successfully' }));
    vi.stubGlobal('fetch', fetchMock);

    const listed = await listRolePermissions(1);
    expect(listed).toEqual({
      ok: true,
      data: [
        { permission_id: 3, permission_name: 'payroll.view', role_id: 1, role_name: 'admin' },
      ],
    });

    expect(await assignRolePermission(1, 4)).toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/roles/1/permissions',
      expect.objectContaining({ method: 'POST', body: JSON.stringify({ permission_id: 4 }) }),
    );

    expect(await removeRolePermission(1, 4)).toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/roles/1/permissions/4',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('surfaces an API failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>().mockResolvedValue(new Response('duplicate', { status: 409 })),
    );

    const result = await assignRolePermission(1, 4);
    expect(result.ok).toBe(false);
    if (!result.ok) {
      expect(result.error.status).toBe(409);
      expect(result.error.message).toContain('duplicate');
    }
  });
});
