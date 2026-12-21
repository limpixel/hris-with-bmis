import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  featureFlagAdminCreate,
  featureFlagAdminList,
  featureFlagAdminUpdate,
} from '../featureFlagAdminApi';
import {
  menuApiCreate,
  menuApiDelete,
  menuApiList,
  menuApiUpdate,
  type MenuInput,
} from '../menuApi';
import {
  permissionApiCreate,
  permissionApiDelete,
  permissionApiList,
  permissionApiUpdate,
} from '../permissionApi';
import {
  roleApiCreate,
  roleApiDelete,
  roleApiList,
  roleApiUpdate,
} from '../roleApi';
import { clearToken } from '../session';
import {
  userApiCreate,
  userApiDelete,
  userApiGetById,
  userApiList,
  userApiUpdate,
} from '../userApi';

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status });

const noContent = () => new Response(null, { status: 204 });

const userRow = {
  id_user: 7,
  username: 'budi',
  email: 'budi@example.com',
  status: 1,
  id_identitas: 'KTP-7',
  id_user_group: 2,
};

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('CRUD user', () => {
  it('lists with filter and pagination, gets, creates, updates, and deletes', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse([userRow]))
      .mockResolvedValueOnce(jsonResponse(userRow))
      .mockResolvedValueOnce(jsonResponse({ ...userRow, id_user: 9, username: 'sari' }))
      .mockResolvedValueOnce(jsonResponse({ ...userRow, username: 'budi-baru' }))
      .mockResolvedValueOnce(noContent());
    vi.stubGlobal('fetch', fetchMock);

    const list = await userApiList({ search: 'budi', status: '1', page: 1, pageSize: 10 });
    expect(list).toEqual({ ok: true, data: { data: [userRow], total: 1 } });
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/users?search=budi&status=1',
      expect.objectContaining({ method: 'GET' }),
    );

    expect(await userApiGetById('7')).toEqual({ ok: true, data: userRow });
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/users/7',
      expect.objectContaining({ method: 'GET' }),
    );

    const created = await userApiCreate({
      username: 'sari',
      email: 'sari@example.com',
      status: 1,
      id_identitas: 'KTP-9',
      id_user_group: 2,
      passwd: 'rahasia',
    });
    expect(created).toMatchObject({ ok: true, data: { id_user: 9, username: 'sari' } });
    expect(fetchMock.mock.calls[2]?.[0]).toBe('/api/users');
    expect(fetchMock.mock.calls[2]?.[1]?.method).toBe('POST');
    expect(JSON.parse(String(fetchMock.mock.calls[2]?.[1]?.body))).toEqual({
      username: 'sari',
      email: 'sari@example.com',
      status: 1,
      id_identitas: 'KTP-9',
      id_user_group: 2,
      passwd: 'rahasia',
    });

    const updated = await userApiUpdate('7', {
      username: 'budi-baru',
      email: null,
      status: 0,
      id_identitas: 'KTP-7',
    });
    expect(updated).toMatchObject({ ok: true, data: { username: 'budi-baru' } });
    const updateBody = JSON.parse(String(fetchMock.mock.calls[3]?.[1]?.body));
    expect(updateBody).toEqual({
      username: 'budi-baru',
      email: null,
      status: 0,
      id_identitas: 'KTP-7',
    });
    expect(updateBody).not.toHaveProperty('passwd');

    expect(await userApiDelete('7')).toEqual({ ok: true, data: undefined });
    expect(fetchMock).toHaveBeenNthCalledWith(
      5,
      '/api/users/7',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });
});

describe('CRUD role dan permission', () => {
  it('lists, creates, updates, and deletes roles', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        jsonResponse({
          data: [
            { id: 1, name: 'admin', guard_name: 'web' },
            { id: 2, name: 'hr', guard_name: 'web' },
          ],
        }),
      )
      .mockResolvedValueOnce(jsonResponse({ id: 3, name: 'payroll', guard_name: 'web' }, 201))
      .mockResolvedValueOnce(jsonResponse({ id: 3, name: 'payroll-baru', guard_name: 'web' }))
      .mockResolvedValueOnce(noContent());
    vi.stubGlobal('fetch', fetchMock);

    expect(await roleApiList({ search: 'web', page: 2, pageSize: 1 })).toEqual({
      ok: true,
      data: { data: [{ id: 2, name: 'hr', guard_name: 'web' }], total: 2 },
    });
    expect(await roleApiCreate({ name: 'payroll', guard_name: 'web' })).toMatchObject({
      ok: true,
      data: { id: 3, name: 'payroll' },
    });
    expect(await roleApiUpdate('3', { name: 'payroll-baru', guard_name: 'web' })).toMatchObject({
      ok: true,
      data: { name: 'payroll-baru' },
    });
    expect(await roleApiDelete('3')).toEqual({ ok: true, data: undefined });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/roles',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/roles',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ name: 'payroll', guard_name: 'web' }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/roles/3',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ name: 'payroll-baru', guard_name: 'web' }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      '/api/roles/3',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('lists, creates, updates, and deletes permissions', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        jsonResponse({
          data: [{ id: 1, name: 'payroll.view', guard_name: 'web' }],
        }),
      )
      .mockResolvedValueOnce(jsonResponse({ id: 2, name: 'payroll.edit', guard_name: 'web' }, 201))
      .mockResolvedValueOnce(jsonResponse({ id: 2, name: 'payroll.manage', guard_name: 'web' }))
      .mockResolvedValueOnce(noContent());
    vi.stubGlobal('fetch', fetchMock);

    expect(await permissionApiList({ search: 'view', page: 1, pageSize: 10 })).toEqual({
      ok: true,
      data: { data: [{ id: 1, name: 'payroll.view', guard_name: 'web' }], total: 1 },
    });
    expect(await permissionApiCreate({ name: 'payroll.edit', guard_name: 'web' })).toMatchObject({
      ok: true,
      data: { id: 2, name: 'payroll.edit' },
    });
    expect(
      await permissionApiUpdate('2', { name: 'payroll.manage', guard_name: 'web' }),
    ).toMatchObject({ ok: true, data: { name: 'payroll.manage' } });
    expect(await permissionApiDelete('2')).toEqual({ ok: true, data: undefined });

    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/permissions/2',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ name: 'payroll.manage', guard_name: 'web' }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      '/api/permissions/2',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });

  it('treats null role and permission lists as empty', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn<typeof fetch>()
        .mockResolvedValueOnce(jsonResponse({ data: null }))
        .mockResolvedValueOnce(jsonResponse({ data: null })),
    );

    expect(await roleApiList({ search: '', page: 1, pageSize: 10 })).toEqual({
      ok: true,
      data: { data: [], total: 0 },
    });
    expect(await permissionApiList({ search: '', page: 1, pageSize: 10 })).toEqual({
      ok: true,
      data: { data: [], total: 0 },
    });
  });
});

describe('CRUD menu', () => {
  const apiMenu = {
    id: 10,
    name: 'Dashboard Payroll',
    order: 2,
    uri: '/payroll/dashboard',
    parent_id: 0,
    application_id: 1,
    active: true,
    permission: null,
    icon: 'Wallet',
  };
  const input: MenuInput = {
    name: 'Dashboard Payroll',
    url: '/payroll/dashboard',
    parent_id: null,
    guard_name: 'web',
    sort_order: 2,
    icon: 'Wallet',
  };

  it('lists with mapping, search, and pagination', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>().mockResolvedValue(jsonResponse({ data: [apiMenu] })),
    );

    expect(await menuApiList({ search: 'payroll', page: 1, pageSize: 10 })).toEqual({
      ok: true,
      data: {
        data: [
          {
            id: 10,
            name: 'Dashboard Payroll',
            url: '/payroll/dashboard',
            parent_id: null,
            guard_name: 'web',
            sort_order: 2,
            icon: 'Wallet',
          },
        ],
        total: 1,
      },
    });
  });

  it('creates, updates, and deletes a menu', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(apiMenu, 201))
      .mockResolvedValueOnce(jsonResponse({ ...apiMenu, name: 'Payroll Dashboard' }))
      .mockResolvedValueOnce(noContent());
    vi.stubGlobal('fetch', fetchMock);

    expect(await menuApiCreate(input)).toMatchObject({
      ok: true,
      data: { id: 10, url: '/payroll/dashboard', parent_id: null, sort_order: 2 },
    });
    expect(await menuApiUpdate('10', { ...input, name: 'Payroll Dashboard' })).toMatchObject({
      ok: true,
      data: { name: 'Payroll Dashboard' },
    });
    expect(await menuApiDelete('10')).toEqual({ ok: true, data: undefined });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/menus',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          name: 'Dashboard Payroll',
          uri: '/payroll/dashboard',
          order: 2,
          parent_id: null,
          icon: 'Wallet',
        }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/menus/10',
      expect.objectContaining({ method: 'PUT' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/menus/10',
      expect.objectContaining({ method: 'DELETE' }),
    );
  });
});

describe('CRUD feature flag', () => {
  const flag = {
    key: 'payroll_beta',
    enabled: true,
    description: 'Payroll beta',
    updated_at: '2026-12-20T08:00:00Z',
  };

  it('lists feature flags and treats null as empty', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn<typeof fetch>()
        .mockResolvedValueOnce(jsonResponse({ data: [flag] }))
        .mockResolvedValueOnce(jsonResponse({ data: null })),
    );

    expect(await featureFlagAdminList()).toEqual({ ok: true, data: [flag] });
    expect(await featureFlagAdminList()).toEqual({ ok: true, data: [] });
  });

  it('creates and updates a feature flag by encoded key', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse(flag, 201))
      .mockResolvedValueOnce(jsonResponse({ ...flag, enabled: false }));
    vi.stubGlobal('fetch', fetchMock);

    expect(
      await featureFlagAdminCreate({
        key: 'payroll_beta',
        description: 'Payroll beta',
        enabled: true,
      }),
    ).toEqual({ ok: true, data: flag });
    expect(
      await featureFlagAdminUpdate('payroll beta', {
        description: 'Payroll beta',
        enabled: false,
      }),
    ).toEqual({ ok: true, data: { ...flag, enabled: false } });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/admin/feature-flags',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          key: 'payroll_beta',
          description: 'Payroll beta',
          enabled: true,
        }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/admin/feature-flags/payroll%20beta',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ description: 'Payroll beta', enabled: false }),
      }),
    );
  });
});
