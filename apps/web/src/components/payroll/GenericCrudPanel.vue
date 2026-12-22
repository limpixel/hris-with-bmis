<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import {
  ChevronLeft,
  ChevronRight,
  Layers,
  Pencil,
  PlusCircle,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-vue-next';
import FormModal from '../kepegawaian/FormModal.vue';
import ConfirmDialog from './ConfirmDialog.vue';
import SearchableSelect from './SearchableSelect.vue';
import { useToast } from '../../composables/useToast';
import {
  createCrudRow,
  deleteCrudRow,
  fieldPayload,
  formatCrudValue,
  listCrudRows,
  runCrudAction,
  toCrudOptions,
  updateCrudRow,
  validateCrudForm,
  type CrudConfig,
  type CrudField,
  type CrudOption,
  type CrudRow,
  type CrudRowAction,
} from '../../services/genericCrud';

const props = defineProps<{ config: CrudConfig }>();

const { showToast } = useToast();

const rows = ref<CrudRow[]>([]);
const loading = ref(false);
const error = ref('');
const searchQuery = ref('');
const currentPage = ref(1);
const perPage = 8;

const isModalOpen = ref(false);
const editingId = ref<string | null>(null);
const submitting = ref(false);
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const form = ref<Record<string, any>>({});
const formErrors = ref<Record<string, string>>({});

const lookupOptions = ref<Record<string, CrudOption[]>>({});
const lookupLoading = ref<Record<string, boolean>>({});
const lookupErrors = ref<Record<string, string>>({});

const pendingDelete = ref<CrudRow | null>(null);
const pendingAction = ref<{ row: CrudRow; action: CrudRowAction } | null>(null);

function initialValue(field: CrudField): unknown {
  if (field.defaultValue !== undefined) return field.defaultValue;
  if (field.type === 'boolean') return false;
  if (field.type === 'select' && field.options?.[0]) return field.options[0].value;
  return '';
}

function clearForm() {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const next: Record<string, any> = {};
  for (const field of props.config.fields) {
    next[field.name] = initialValue(field);
  }
  form.value = next;
  formErrors.value = {};
}

function clearFieldError(name: string) {
  if (!formErrors.value[name]) return;
  const next = { ...formErrors.value };
  delete next[name];
  formErrors.value = next;
}

function toInputValue(field: CrudField, value: unknown): unknown {
  if (value === null || value === undefined) {
    if (field.type === 'boolean') return false;
    if (field.type === 'select' && field.options?.[0]) return field.options[0].value;
    return '';
  }
  if (field.type === 'boolean') return Boolean(value);
  if (field.type === 'json') return JSON.stringify(value, null, 2);
  if (field.type === 'datetime' && typeof value === 'string') {
    return value.length >= 16 ? value.slice(0, 16) : value;
  }
  if (field.type === 'date' && typeof value === 'string') {
    return value.slice(0, 10);
  }
  if (field.type === 'time' && typeof value === 'string') {
    return value.slice(0, 5);
  }
  return value;
}

async function load(showError = true) {
  loading.value = true;
  error.value = '';
  try {
    rows.value = await listCrudRows(props.config.endpoint);
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Gagal memuat data';
    if (showError) error.value = message;
    showToast(message, 'error');
  } finally {
    loading.value = false;
  }
}

async function loadLookups() {
  const fields = props.config.fields.filter((field) => field.optionsEndpoint);
  lookupOptions.value = {};
  lookupLoading.value = {};
  lookupErrors.value = {};
  await Promise.all(
    fields.map(async (field) => {
      const endpoint = field.optionsEndpoint;
      if (!endpoint) return;
      lookupLoading.value = { ...lookupLoading.value, [field.name]: true };
      try {
        const items = await listCrudRows(endpoint);
        lookupOptions.value = {
          ...lookupOptions.value,
          [field.name]: toCrudOptions(items, field.labelFormatter),
        };
      } catch (e: unknown) {
        lookupErrors.value = {
          ...lookupErrors.value,
          [field.name]: e instanceof Error ? e.message : 'Gagal memuat pilihan',
        };
      } finally {
        lookupLoading.value = { ...lookupLoading.value, [field.name]: false };
      }
    }),
  );
}

onMounted(() => {
  clearForm();
  void load(false);
  void loadLookups();
});

watch(
  () => props.config.endpoint,
  () => {
    searchQuery.value = '';
    currentPage.value = 1;
    clearForm();
    void load(false);
    void loadLookups();
  },
);

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q) return rows.value;
  const fields = props.config.searchFields?.length
    ? props.config.searchFields
    : props.config.columns.map((column) => column.name);
  return rows.value.filter((row) =>
    fields.some((name) => {
      if (String(row[name] ?? '').toLowerCase().includes(q)) return true;
      const column = props.config.columns.find((item) => item.name === name);
      return column ? cellValue(row, column).toLowerCase().includes(q) : false;
    }),
  );
});

const totalPages = computed(() => Math.max(1, Math.ceil(filteredRows.value.length / perPage)));

const paginatedRows = computed(() => {
  const start = (currentPage.value - 1) * perPage;
  return filteredRows.value.slice(start, start + perPage);
});

watch(searchQuery, () => {
  currentPage.value = 1;
});

watch(totalPages, (max) => {
  if (currentPage.value > max) currentPage.value = max;
});

function cellValue(row: CrudRow, column: CrudConfig['columns'][number]): string {
  const options = lookupOptions.value[column.name];
  if (options) {
    const match = options.find((option) => option.value === String(row[column.name] ?? ''));
    if (match) return match.label;
  }
  return formatCrudValue(row[column.name], column.type);
}

function rowId(row: CrudRow): string {
  return String(row.id ?? '');
}

function openCreate() {
  editingId.value = null;
  clearForm();
  isModalOpen.value = true;
}

function openEdit(row: CrudRow) {
  editingId.value = rowId(row);
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const next: Record<string, any> = {};
  for (const field of props.config.fields) {
    next[field.name] = toInputValue(field, row[field.name]);
  }
  form.value = next;
  formErrors.value = {};
  isModalOpen.value = true;
}

async function save() {
  const errors = validateCrudForm(props.config.fields, form.value);
  formErrors.value = errors;
  if (Object.keys(errors).length > 0) {
    const hasRequired = Object.values(errors).some((message) => message.includes('wajib diisi'));
    showToast(hasRequired ? 'Lengkapi data yang wajib diisi.' : 'Periksa kembali isian form.', 'error');
    return;
  }
  submitting.value = true;
  try {
    const partial = editingId.value !== null;
    const body = fieldPayload(props.config.fields, form.value, partial);
    if (partial) {
      await updateCrudRow(props.config.endpoint, editingId.value!, body);
      showToast(`${props.config.title} berhasil diperbarui.`, 'success');
    } else {
      await createCrudRow(props.config.endpoint, body);
      showToast(`${props.config.title} berhasil ditambahkan.`, 'success');
    }
    isModalOpen.value = false;
    await load(false);
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal menyimpan data', 'error');
  } finally {
    submitting.value = false;
  }
}

async function confirmDelete() {
  const row = pendingDelete.value;
  pendingDelete.value = null;
  if (!row) return;
  try {
    await deleteCrudRow(props.config.endpoint, rowId(row));
    showToast(`${props.config.title} berhasil dihapus.`, 'success');
    await load(false);
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal menghapus data', 'error');
  }
}

async function confirmAction() {
  const pending = pendingAction.value;
  pendingAction.value = null;
  if (!pending) return;
  try {
    await runCrudAction(props.config.endpoint, rowId(pending.row), pending.action.path);
    showToast(`${pending.action.label} berhasil diproses.`, 'success');
    await load(false);
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal memproses aksi', 'error');
  }
}

function visibleActions(row: CrudRow): CrudRowAction[] {
  return (props.config.actions ?? []).filter((action) => !action.visible || action.visible(row));
}

async function handleRowAction(row: CrudRow, action: CrudRowAction) {
  if (action.confirm) {
    pendingAction.value = { row, action };
    return;
  }
  try {
    await runCrudAction(props.config.endpoint, rowId(row), action.path);
    showToast(`${action.label} berhasil diproses.`, 'success');
    await load(false);
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal memproses aksi', 'error');
  }
}

function statusBadgeClass(value: unknown): string {
  const text = String(value ?? '').toUpperCase();
  if (['APPROVED', 'ACTIVE', 'CALCULATED', 'VERIFIED', 'COMPLETED', 'PAID', 'LOCKED', 'POSTED'].includes(text)) {
    return 'bg-emerald-50 text-emerald-700 border-emerald-200';
  }
  if (['REJECTED', 'CANCELLED', 'FAILED', 'ERROR', 'CLOSED'].includes(text)) {
    return 'bg-rose-50 text-rose-700 border-rose-200';
  }
  if (['SUBMITTED', 'PENDING', 'PLANNED', 'DRAFT', 'OPEN'].includes(text)) {
    return 'bg-amber-50 text-amber-700 border-amber-200';
  }
  return 'bg-slate-100 text-slate-700 border-slate-200';
}

function actionClass(tone: CrudRowAction['tone']): string {
  if (tone === 'danger') return 'text-rose-700 border-rose-200 hover:bg-rose-50';
  if (tone === 'success') return 'text-emerald-700 border-emerald-200 hover:bg-emerald-50';
  return 'text-[#0058BE] border-blue-200 hover:bg-blue-50';
}

function fieldInputClass(hasError = false): string {
  return [
    'w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none transition-colors',
    hasError ? 'border-rose-300 focus:border-rose-500' : 'border-slate-200 focus:border-[#0058BE]',
  ].join(' ');
}
</script>

<template>
  <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
    <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3 bg-white">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-[#0058BE]">
          <Layers :size="18" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h2 class="text-sm font-bold text-slate-800">{{ config.title }}</h2>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
              {{ rows.length }} Data
            </span>
          </div>
          <p class="text-xs text-slate-400 mt-0.5">{{ config.subtitle }}</p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-300 bg-white text-slate-700 hover:bg-slate-50 text-xs font-semibold transition-colors cursor-pointer"
          @click="load()"
        >
          <RefreshCw :size="13" :class="loading ? 'animate-spin' : ''" />
          <span>Muat Ulang</span>
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
          @click="openCreate"
        >
          <PlusCircle :size="14" />
          <span>{{ config.addLabel ?? `Tambah ${config.title}` }}</span>
        </button>
      </div>
    </div>

    <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
      <div class="relative min-w-[240px] max-w-sm flex-1">
        <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <input
          v-model="searchQuery"
          type="text"
          :aria-label="`Cari ${config.title}`"
          :placeholder="`Cari ${config.title.toLowerCase()}...`"
          class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE] transition-colors"
        />
      </div>
      <span class="text-xs text-slate-500 font-medium">
        Menampilkan {{ paginatedRows.length }} dari {{ filteredRows.length }} entri
      </span>
    </div>

    <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
      <span>Data gagal dimuat: {{ error }}</span>
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
        @click="load()"
      >
        Coba lagi
      </button>
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
            <th v-for="column in config.columns" :key="column.name" class="px-5 py-3 whitespace-nowrap">
              {{ column.label }}
            </th>
            <th class="px-5 py-3 text-right w-24">AKSI</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-if="loading">
            <td :colspan="config.columns.length + 1" class="px-5 py-8 text-center text-slate-400">
              Memuat data...
            </td>
          </tr>

          <template v-else>
            <tr
              v-for="row in paginatedRows"
              :key="rowId(row)"
              class="hover:bg-slate-50/80 transition-colors"
            >
              <td
                v-for="column in config.columns"
                :key="column.name"
                class="px-5 py-3.5 align-top"
                :class="column.type === 'currency' ? 'font-mono text-slate-800 whitespace-nowrap' : 'text-slate-700'"
              >
                <template v-if="column.type === 'boolean'">
                  <span
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border"
                    :class="row[column.name] ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="row[column.name] ? 'bg-emerald-500' : 'bg-slate-400'"></span>
                    {{ row[column.name] ? 'Aktif' : 'Nonaktif' }}
                  </span>
                </template>
                <template v-else-if="column.type === 'status'">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-semibold border"
                    :class="statusBadgeClass(row[column.name])"
                  >
                    {{ row[column.name] ?? '-' }}
                  </span>
                </template>
                <template v-else>
                  <span :title="typeof row[column.name] === 'string' ? String(row[column.name]) : undefined">
                    {{ cellValue(row, column) }}
                  </span>
                </template>
              </td>
              <td class="px-5 py-3.5 text-right whitespace-nowrap">
                <div class="flex flex-wrap items-center justify-end gap-1">
                  <button
                    v-for="action in visibleActions(row)"
                    :key="action.path"
                    type="button"
                    class="px-2 py-1 rounded-md text-[11px] font-semibold border transition-colors cursor-pointer"
                    :class="actionClass(action.tone)"
                    @click="handleRowAction(row, action)"
                  >
                    {{ action.label }}
                  </button>
                  <button
                    type="button"
                    class="p-1.5 text-slate-400 hover:text-slate-600 rounded-lg hover:bg-slate-100 transition-colors cursor-pointer"
                    :aria-label="`Ubah ${config.title}`"
                    @click="openEdit(row)"
                  >
                    <Pencil :size="15" />
                  </button>
                  <button
                    v-if="config.canDelete !== false"
                    type="button"
                    class="p-1.5 text-slate-400 hover:text-rose-600 rounded-lg hover:bg-rose-50 transition-colors cursor-pointer"
                    :aria-label="`Hapus ${config.title}`"
                    @click="pendingDelete = row"
                  >
                    <Trash2 :size="15" />
                  </button>
                </div>
              </td>
            </tr>

            <tr v-if="paginatedRows.length === 0">
              <td :colspan="config.columns.length + 1" class="px-5 py-8 text-center text-slate-400">
                Belum ada data {{ config.title.toLowerCase() }}.
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <div class="px-5 py-3.5 border-t border-slate-100 bg-white flex items-center justify-between text-xs text-slate-500">
      <span>Halaman {{ currentPage }} dari {{ totalPages }}</span>
      <div class="flex items-center gap-1">
        <button
          type="button"
          :disabled="currentPage === 1"
          class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
          @click="currentPage--"
        >
          <ChevronLeft :size="13" />
          <span>Sebelumnya</span>
        </button>
        <button
          type="button"
          :disabled="currentPage >= totalPages"
          class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
          @click="currentPage++"
        >
          <span>Selanjutnya</span>
          <ChevronRight :size="13" />
        </button>
      </div>
    </div>

    <FormModal
      :is-open="isModalOpen"
      :title="editingId ? `Ubah ${config.title}` : `Tambah ${config.title}`"
      :is-submitting="submitting"
      :novalidate="true"
      @submit="save"
      @cancel="isModalOpen = false"
    >
      <div
        v-for="field in config.fields"
        :key="field.name"
        class="space-y-1.5"
        :class="field.fullWidth || field.type === 'textarea' || field.type === 'json' ? 'sm:col-span-2' : ''"
      >
        <label :for="`crud-${config.key}-${field.name}`" class="block text-xs font-bold text-slate-700">
          {{ field.label }}
          <span v-if="field.required" class="text-rose-500 ml-0.5">*</span>
        </label>

        <template v-if="field.type === 'boolean'">
          <label class="inline-flex items-center gap-2 text-xs text-slate-600 cursor-pointer py-2">
            <input
              :id="`crud-${config.key}-${field.name}`"
              v-model="form[field.name]"
              type="checkbox"
              class="rounded border-slate-300 text-[#0058BE] focus:ring-[#0058BE]"
              @change="clearFieldError(field.name)"
            />
            <span>{{ form[field.name] ? 'Ya' : 'Tidak' }}</span>
          </label>
        </template>

        <template v-else-if="field.type === 'select' && field.optionsEndpoint">
          <SearchableSelect
            :id="`crud-${config.key}-${field.name}`"
            :model-value="form[field.name]"
            :options="lookupOptions[field.name] ?? []"
            :loading="lookupLoading[field.name] ?? false"
            :invalid="Boolean(formErrors[field.name])"
            :placeholder="`Cari ${field.label}...`"
            @update:model-value="(value) => { form[field.name] = value; clearFieldError(field.name); }"
          />
          <p v-if="lookupErrors[field.name]" class="text-[11px] text-rose-500">
            {{ lookupErrors[field.name] }}
          </p>
        </template>

        <template v-else-if="field.type === 'select'">
          <select
            :id="`crud-${config.key}-${field.name}`"
            v-model="form[field.name]"
            :required="field.required"
            :aria-invalid="Boolean(formErrors[field.name]) || undefined"
            :class="fieldInputClass(Boolean(formErrors[field.name]))"
            @change="clearFieldError(field.name)"
          >
            <option value="">Pilih {{ field.label }}</option>
            <option v-for="option in field.options" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
        </template>

        <template v-else-if="field.type === 'textarea' || field.type === 'json'">
          <textarea
            :id="`crud-${config.key}-${field.name}`"
            v-model="form[field.name]"
            rows="3"
            :required="field.required"
            :aria-invalid="Boolean(formErrors[field.name]) || undefined"
            :placeholder="field.placeholder ?? (field.type === 'json' ? '{ }' : '')"
            :class="fieldInputClass(Boolean(formErrors[field.name]))"
            @input="clearFieldError(field.name)"
          ></textarea>
        </template>

        <template v-else>
          <input
            :id="`crud-${config.key}-${field.name}`"
            v-model="form[field.name]"
            :type="field.type === 'number' ? 'number' : field.type === 'date' ? 'date' : field.type === 'time' ? 'time' : field.type === 'datetime' ? 'datetime-local' : 'text'"
            :required="field.required"
            :aria-invalid="Boolean(formErrors[field.name]) || undefined"
            :placeholder="field.placeholder ?? (field.type === 'uuid' ? 'UUID' : '')"
            :class="fieldInputClass(Boolean(formErrors[field.name]))"
            @input="clearFieldError(field.name)"
          />
        </template>

        <p v-if="formErrors[field.name]" class="text-[11px] text-rose-500">
          {{ formErrors[field.name] }}
        </p>
        <p v-if="field.hint" class="text-[11px] text-slate-400">{{ field.hint }}</p>
      </div>
    </FormModal>

    <ConfirmDialog
      :is-open="pendingDelete !== null"
      :title="`Hapus ${config.title}?`"
      message="Data yang dihapus tidak bisa dikembalikan."
      confirm-text="Hapus"
      cancel-text="Batal"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="pendingDelete = null"
    />

    <ConfirmDialog
      :is-open="pendingAction !== null"
      :title="`${pendingAction?.action.label ?? ''}?`"
      :message="pendingAction?.action.confirm ?? ''"
      :confirm-text="pendingAction?.action.label ?? 'Lanjutkan'"
      cancel-text="Batal"
      :danger="pendingAction?.action.tone === 'danger'"
      @confirm="confirmAction"
      @cancel="pendingAction = null"
    />
  </div>
</template>
