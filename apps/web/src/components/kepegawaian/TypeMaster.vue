<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Pencil, PlusCircle, Trash2 } from 'lucide-vue-next';
import FormModal from './FormModal.vue';
import ActiveToggle from './ActiveToggle.vue';
import FormField from '../payroll/FormField.vue';
import ConfirmDialog from '../payroll/ConfirmDialog.vue';
import { useToast } from '../../composables/useToast';
import { orgApi, OrgApiError } from '../../services/orgApi';
import type { TypeInput, TypeItem, TypeKind } from '../../types/organization';

const props = defineProps<{
  kind: TypeKind;
  title: string;
  noun: string;
  usedBy: string;
}>();

const { showToast } = useToast();

const rows = ref<TypeItem[]>([]);
const loading = ref(true);
const loadError = ref('');

const load = async (): Promise<void> => {
  loading.value = true;
  loadError.value = '';
  try {
    const items = await orgApi.listTypes(props.kind);
    rows.value = items.sort((a, b) => a.name.localeCompare(b.name, 'id'));
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : `Gagal memuat ${props.noun}.`;
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  void load();
});

const mode = ref<'create' | 'edit'>('create');
const editingId = ref<string | null>(null);
const formOpen = ref(false);
const formSubmitting = ref(false);
const formErrors = ref<Record<string, string>>({});
const form = ref<TypeInput>({
  code: '',
  name: '',
  description: '',
  isActive: true,
});

const modalTitle = computed(() => `${mode.value === 'edit' ? 'Ubah' : 'Tambah'} ${props.noun}`);
const submitText = computed(() => (mode.value === 'edit' ? 'Simpan Perubahan' : 'Simpan'));
const deleteTitle = computed(() => `Hapus ${props.noun}?`);

const openCreate = (): void => {
  mode.value = 'create';
  editingId.value = null;
  form.value = { code: '', name: '', description: '', isActive: true };
  formErrors.value = {};
  formOpen.value = true;
};

const openEdit = (row: TypeItem): void => {
  mode.value = 'edit';
  editingId.value = row.id;
  form.value = {
    code: row.code,
    name: row.name,
    description: row.description,
    isActive: row.isActive,
  };
  formErrors.value = {};
  formOpen.value = true;
};

const validateForm = (): boolean => {
  const errors: Record<string, string> = {};
  if (!form.value.name.trim()) errors.name = 'Nama jenis wajib diisi.';
  if (!form.value.code.trim()) errors.code = 'Kode wajib diisi.';
  formErrors.value = errors;
  return Object.keys(errors).length === 0;
};

const submitForm = async (): Promise<void> => {
  if (!validateForm()) return;
  formSubmitting.value = true;
  try {
    const editing = mode.value === 'edit';
    await orgApi.saveType(props.kind, form.value, editing ? editingId.value ?? undefined : undefined);
    showToast(editing ? 'Data berhasil diperbarui' : 'Data berhasil disimpan', 'success');
    formOpen.value = false;
    await load();
  } catch (error) {
    if (error instanceof OrgApiError) {
      formErrors.value = error.fieldErrors;
      showToast(error.message, 'error');
    } else {
      showToast(error instanceof Error ? error.message : 'Gagal menyimpan data.', 'error');
    }
  } finally {
    formSubmitting.value = false;
  }
};

const deleteOpen = ref(false);
const deleteTarget = ref<TypeItem | null>(null);
const deleteMessage = computed(() =>
  deleteTarget.value ? `${deleteTarget.value.name} akan dihapus dari daftar pilihan.` : '',
);

const openDelete = (row: TypeItem): void => {
  deleteTarget.value = row;
  deleteOpen.value = true;
};

const confirmDelete = async (): Promise<void> => {
  if (!deleteTarget.value) return;
  const target = deleteTarget.value;
  deleteOpen.value = false;
  try {
    await orgApi.deleteType(props.kind, target.id);
    showToast('Data berhasil dihapus', 'success');
    await load();
  } catch (error) {
    showToast(error instanceof Error ? error.message : 'Gagal menghapus data.', 'error');
  }
};
</script>

<template>
  <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
    <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
      <div>
        <div class="flex items-center gap-2">
          <h2 class="text-sm font-bold text-slate-800">{{ title }}</h2>
          <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
            {{ rows.length }} jenis
          </span>
        </div>
        <p class="text-xs text-slate-400 mt-0.5">Pilihan {{ noun }} yang dipakai pada formulir organisasi.</p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
        @click="openCreate"
      >
        <PlusCircle :size="14" />
        <span>Tambah Jenis</span>
      </button>
    </div>

    <div
      v-if="loadError"
      role="alert"
      class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-700"
    >
      {{ loadError }}
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
            <th class="px-5 py-3 w-10">No</th>
            <th class="px-5 py-3">Kode</th>
            <th class="px-5 py-3">Nama</th>
            <th class="px-5 py-3">Deskripsi</th>
            <th class="px-5 py-3 text-center" :title="`Jumlah ${usedBy} yang memakai jenis ini`">Dipakai</th>
            <th class="px-5 py-3">Status</th>
            <th class="px-5 py-3 text-right w-24">Aksi</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-if="loading">
            <td colspan="7" class="px-5 py-8 text-center text-slate-400">Memuat data...</td>
          </tr>

          <template v-else>
            <tr
              v-for="(row, index) in rows"
              :key="row.id"
              class="hover:bg-slate-50/80 transition-colors"
            >
              <td class="px-5 py-3.5 text-slate-400">{{ index + 1 }}</td>
              <td class="px-5 py-3.5 font-mono font-semibold text-slate-800">{{ row.code }}</td>
              <td class="px-5 py-3.5 font-medium text-slate-900">{{ row.name }}</td>
              <td class="px-5 py-3.5 text-slate-600 max-w-[280px]">{{ row.description || '—' }}</td>
              <td class="px-5 py-3.5 text-center">
                <span
                  class="inline-flex items-center justify-center min-w-6 h-6 px-1.5 rounded-md font-semibold"
                  :class="row.usageCount > 0 ? 'bg-slate-100 text-slate-700' : 'bg-slate-50 text-slate-400'"
                  :title="`Dipakai oleh ${row.usageCount} ${usedBy}`"
                >
                  {{ row.usageCount }}
                </span>
              </td>
              <td class="px-5 py-3.5">
                <span
                  v-if="row.isActive"
                  class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
                  Aktif
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold bg-slate-100 text-slate-600 border border-slate-200"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-slate-400"></span>
                  Nonaktif
                </span>
              </td>
              <td class="px-5 py-3.5 text-right whitespace-nowrap">
                <div class="flex items-center justify-end gap-1">
                  <button
                    type="button"
                    class="p-1.5 text-slate-400 hover:text-slate-600 rounded-lg hover:bg-slate-100 transition-colors cursor-pointer"
                    :aria-label="`Ubah jenis ${row.code}`"
                    @click="openEdit(row)"
                  >
                    <Pencil :size="15" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 text-slate-400 hover:text-rose-600 rounded-lg hover:bg-rose-50 transition-colors cursor-pointer"
                    :aria-label="`Hapus jenis ${row.code}`"
                    @click="openDelete(row)"
                  >
                    <Trash2 :size="15" />
                  </button>
                </div>
              </td>
            </tr>

            <tr v-if="rows.length === 0">
              <td colspan="7" class="px-5 py-8 text-center text-slate-400">
                Belum ada {{ noun }}. Tambahkan {{ noun }} agar bisa dipilih pada formulir.
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <FormModal
      :is-open="formOpen"
      :title="modalTitle"
      :submit-text="submitText"
      :is-submitting="formSubmitting"
      @submit="submitForm"
      @cancel="formOpen = false"
    >
      <FormField id="t-name" label="Nama Jenis" required :error="formErrors.name">
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.name"
            type="text"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField id="t-code" label="Kode" required :error="formErrors.code">
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.code"
            type="text"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField id="t-desc" label="Deskripsi" class="sm:col-span-2">
        <template #default="{ id }">
          <textarea
            :id="id"
            v-model="form.description"
            rows="3"
            class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary"
          />
        </template>
      </FormField>

      <div class="sm:col-span-2">
        <ActiveToggle
          v-model="form.isActive"
          label="Jenis aktif"
          description="Jenis nonaktif tetap tersimpan tetapi tidak muncul pada pilihan formulir baru."
        />
      </div>
    </FormModal>

    <ConfirmDialog
      :is-open="deleteOpen"
      :title="deleteTitle"
      :message="deleteMessage"
      confirm-text="Hapus"
      cancel-text="Batal"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="deleteOpen = false"
    />
  </div>
</template>
