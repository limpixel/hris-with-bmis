import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';

import GenericCrudPanel from '../GenericCrudPanel.vue';
import type { CrudConfig } from '../../../services/genericCrud';
import { clearToken } from '../../../services/session';

const config: CrudConfig = {
  key: 'employees',
  title: 'Karyawan',
  subtitle: 'Data induk karyawan.',
  endpoint: '/master/employees',
  fields: [
    { name: 'employee_number', label: 'Nomor Induk Pegawai', required: true },
    {
      name: 'employment_type_id',
      label: 'Tipe Kepegawaian',
      type: 'select',
      optionsEndpoint: '/master/employment_types',
      required: true,
    },
  ],
  columns: [{ name: 'employee_number', label: 'NIP' }],
};

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status });

function mockCrudFetch() {
  const fetchMock = vi.fn<typeof fetch>(async (input, init) => {
    const url = String(input);
    const method = init?.method ?? 'GET';
    if (url.endsWith('/api/master/employment_types')) {
      return jsonResponse({
        data: [{ id: 'type-1', code: 'PNS', name: 'Pegawai Negeri Sipil' }],
      });
    }
    if (url.endsWith('/api/master/employees') && method === 'POST') {
      return jsonResponse({ id: 'emp-1' }, 201);
    }
    if (url.endsWith('/api/master/employees')) {
      return jsonResponse({ data: [] });
    }
    return jsonResponse({});
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

async function openCreateForm() {
  const wrapper = mount(GenericCrudPanel, {
    props: { config },
    global: { stubs: { Teleport: true } },
  });
  await flushPromises();
  const addButton = wrapper
    .findAll('button')
    .find((button) => button.text().includes('Tambah Karyawan'));
  expect(addButton).toBeTruthy();
  await addButton!.trigger('click');
  await flushPromises();
  return wrapper;
}

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('GenericCrudPanel validation', () => {
  it('menolak create jika field wajib kosong', async () => {
    const fetchMock = mockCrudFetch();
    const wrapper = await openCreateForm();

    await wrapper.get('form').trigger('submit');
    await flushPromises();

    const postCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST');
    expect(postCalls).toHaveLength(0);
    expect(wrapper.text()).toContain('Nomor Induk Pegawai wajib diisi.');
    expect(wrapper.text()).toContain('Tipe Kepegawaian wajib diisi.');
  });

  it('mengirim create setelah semua field wajib terisi', async () => {
    const fetchMock = mockCrudFetch();
    const wrapper = await openCreateForm();

    await wrapper.get('#crud-employees-employee_number').setValue('EMP002');
    const typeSelect = wrapper.get('#crud-employees-employment_type_id');
    await typeSelect.trigger('focus');
    await typeSelect.setValue('PNS');
    await wrapper.get('[role="option"]').trigger('mousedown');
    await wrapper.get('form').trigger('submit');
    await flushPromises();

    const postCalls = fetchMock.mock.calls.filter(([, init]) => init?.method === 'POST');
    expect(postCalls).toHaveLength(1);
    expect(JSON.parse(String(postCalls[0]?.[1]?.body))).toEqual({
      employee_number: 'EMP002',
      employment_type_id: 'PNS - Pegawai Negeri Sipil',
    });
  });
});
