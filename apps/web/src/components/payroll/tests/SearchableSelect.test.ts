import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';

import SearchableSelect from '../SearchableSelect.vue';

const options = [
  { value: '1', label: 'PNS - Pegawai Negeri Sipil' },
  { value: '2', label: 'PPPK - Pegawai Pemerintah dengan Perjanjian Kerja' },
];

describe('SearchableSelect', () => {
  it('menampilkan label opsi yang sedang terpilih', () => {
    const wrapper = mount(SearchableSelect, {
      props: { modelValue: '2', options },
    });

    expect((wrapper.get('input').element as HTMLInputElement).value).toBe(
      'PPPK - Pegawai Pemerintah dengan Perjanjian Kerja',
    );
  });

  it('memfilter opsi saat diketik dan memilih opsi lewat klik', async () => {
    const wrapper = mount(SearchableSelect, {
      props: { modelValue: '', options },
    });

    const input = wrapper.get('input');
    await input.trigger('focus');
    await input.setValue('PPPK');

    expect(wrapper.text()).toContain('PPPK - Pegawai Pemerintah dengan Perjanjian Kerja');
    expect(wrapper.text()).not.toContain('PNS - Pegawai Negeri Sipil');

    await wrapper.get('[role="option"]').trigger('mousedown');

    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['2']);
  });

  it('mengosongkan pilihan lewat tombol hapus', async () => {
    const wrapper = mount(SearchableSelect, {
      props: { modelValue: '1', options },
    });

    await wrapper.get('button[aria-label="Kosongkan pilihan"]').trigger('mousedown');

    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['']);
  });
});
