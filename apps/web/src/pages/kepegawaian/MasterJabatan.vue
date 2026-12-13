<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import {
  Briefcase,
  ChevronLeft,
  ChevronRight,
  Pencil,
  PlusCircle,
  Search,
  Trash2,
} from 'lucide-vue-next';
import FormModal from '../../components/kepegawaian/FormModal.vue';
import ActiveToggle from '../../components/kepegawaian/ActiveToggle.vue';
import FormField from '../../components/payroll/FormField.vue';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import { useToast } from '../../composables/useToast';
import { orgApi, OrgApiError } from '../../services/orgApi';
import { descendantIds, unitPath, withCurrentRef } from '../../utils/organization';
import type {
  OrgReferences,
  OrgUnit,
  Position,
  PositionInput,
} from '../../types/organization';

const route = useRoute();
const { showToast } = useToast();

const positions = ref<Position[]>([]);
const units = ref<OrgUnit[]>([]);
const references = ref<OrgReferences | null>(null);
const loading = ref(true);
const loadError = ref('');

const searchQuery = ref('');
const unitFilter = ref(typeof route.query.unit === 'string' ? route.query.unit : '');
const typeFilter = ref('ALL');
const statusFilter = ref<'ALL' | 'Aktif' | 'Nonaktif'>('ALL');
const currentPage = ref(1);
const perPage = 10;

const load = async (): Promise<void> => {
  loading.value = true;
  loadError.value = '';
  try {
    const [positionRows, unitRows, orgReferences] = await Promise.all([
      orgApi.listPositions(),
      orgApi.listUnits(),
      orgApi.getOrgReferences(),
    ]);
    positions.value = positionRows;
    units.value = unitRows;
    references.value = orgReferences;
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : 'Gagal memuat data jabatan.';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  void load();
});

const filteredPositions = computed(() => {
  const query = searchQuery.value.trim().toLowerCase();
  const allowedUnits = unitFilter.value
    ? descendantIds(units.value, unitFilter.value)
    : null;

  return positions.value.filter((position) => {
    const matchSearch =
      !query ||
      position.name.toLowerCase().includes(query) ||
      position.code.toLowerCase().includes(query);
    const matchUnit = !allowedUnits || allowedUnits.has(position.organizationUnitId);
    const matchType = typeFilter.value === 'ALL' || position.positionTypeId === typeFilter.value;
    const status = position.isActive ? 'Aktif' : 'Nonaktif';
    const matchStatus = statusFilter.value === 'ALL' || statusFilter.value === status;
    return matchSearch && matchUnit && matchType && matchStatus;
  });
});

const isFiltering = computed(
  () =>
    searchQuery.value.trim() !== '' ||
    unitFilter.value !== '' ||
    typeFilter.value !== 'ALL' ||
    statusFilter.value !== 'ALL',
);

const totalPages = computed(() => Math.ceil(filteredPositions.value.length / perPage) || 1);

const paginatedPositions = computed(() => {
  const start = (currentPage.value - 1) * perPage;
  return filteredPositions.value.slice(start, start + perPage);
});

watch([searchQuery, unitFilter, typeFilter, statusFilter], () => {
  currentPage.value = 1;
});

watch(totalPages, (value) => {
  if (currentPage.value > value) currentPage.value = value;
});

const resetFilters = (): void => {
  searchQuery.value = '';
  unitFilter.value = '';
  typeFilter.value = 'ALL';
  statusFilter.value = 'ALL';
};

const unitLabel = (unitId: string): string => unitPath(unitId, units.value) || '-';
const echelonLabel = (position: Position): string =>
  position.echelonName && position.echelonName !== '-' ? position.echelonName : '—';

const mode = ref<'create' | 'edit'>('create');
const editingId = ref<string | null>(null);
const formOpen = ref(false);
const formSubmitting = ref(false);
const formErrors = ref<Record<string, string>>({});
const form = ref<PositionInput>({
  organizationUnitId: '',
  code: '',
  name: '',
  positionTypeId: '',
  parentPositionId: '',
  echelonId: '',
  allowsMultipleHolders: true,
  levelLabel: '',
  description: '',
  isActive: true,
});

const modalTitle = computed(() => (mode.value === 'edit' ? 'Ubah Jabatan' : 'Tambah Jabatan'));
const submitText = computed(() => (mode.value === 'edit' ? 'Simpan Perubahan' : 'Simpan'));

const unitOptions = computed(() =>
  units.value
    .filter((unit) => unit.isActive || unit.id === form.value.organizationUnitId)
    .sort((a, b) => unitPath(a.id, units.value).localeCompare(unitPath(b.id, units.value), 'id')),
);

const parentOptions = computed(() =>
  positions.value
    .filter((position) => position.id !== editingId.value)
    .sort((a, b) => a.name.localeCompare(b.name, 'id')),
);

const currentPosition = computed(
  () => positions.value.find((position) => position.id === editingId.value) ?? null,
);

const positionTypeOptions = computed(() =>
  withCurrentRef(
    references.value?.positionTypes ?? [],
    form.value.positionTypeId,
    currentPosition.value?.positionTypeName ?? '',
  ),
);

const echelonOptions = computed(() =>
  withCurrentRef(
    references.value?.echelons ?? [],
    form.value.echelonId,
    currentPosition.value?.echelonName ?? '',
  ),
);

const openCreate = (): void => {
  mode.value = 'create';
  editingId.value = null;
  form.value = {
    organizationUnitId: '',
    code: '',
    name: '',
    positionTypeId: '',
    parentPositionId: '',
    echelonId: '',
    allowsMultipleHolders: true,
    levelLabel: '',
    description: '',
    isActive: true,
  };
  formErrors.value = {};
  formOpen.value = true;
};

const openEdit = (position: Position): void => {
  mode.value = 'edit';
  editingId.value = position.id;
  form.value = {
    organizationUnitId: position.organizationUnitId,
    code: position.code,
    name: position.name,
    positionTypeId: position.positionTypeId,
    parentPositionId: position.parentPositionId,
    echelonId: position.echelonId,
    allowsMultipleHolders: position.allowsMultipleHolders,
    levelLabel: position.levelLabel,
    description: position.description,
    isActive: position.isActive,
  };
  formErrors.value = {};
  formOpen.value = true;
};

const validateForm = (): boolean => {
  const errors: Record<string, string> = {};
  if (!form.value.name.trim()) errors.name = 'Nama jabatan wajib diisi.';
  if (!form.value.code.trim()) errors.code = 'Kode jabatan wajib diisi.';
  if (!form.value.organizationUnitId) errors.organizationUnitId = 'Unit organisasi tidak valid.';
  if (!form.value.positionTypeId) errors.positionTypeId = 'Jenis jabatan tidak valid.';
  formErrors.value = errors;
  return Object.keys(errors).length === 0;
};

const submitForm = async (): Promise<void> => {
  if (!validateForm()) return;
  formSubmitting.value = true;
  try {
    const editing = mode.value === 'edit';
    await orgApi.savePosition(form.value, editing ? editingId.value ?? undefined : undefined);
    showToast(
      editing ? 'Data jabatan berhasil diperbarui' : 'Jabatan berhasil ditambahkan',
      'success',
    );
    formOpen.value = false;
    await load();
  } catch (error) {
    if (error instanceof OrgApiError) {
      formErrors.value = error.fieldErrors;
      showToast(error.message, 'error');
    } else {
      showToast(error instanceof Error ? error.message : 'Gagal menyimpan jabatan.', 'error');
    }
  } finally {
    formSubmitting.value = false;
  }
};

const deleteOpen = ref(false);
const deleteTarget = ref<Position | null>(null);
const deleteMessage = computed(() =>
  deleteTarget.value
    ? `Jabatan "${deleteTarget.value.name}" akan dihapus. Data historis tetap tersimpan.`
    : '',
);

const openDelete = (position: Position): void => {
  deleteTarget.value = position;
  deleteOpen.value = true;
};

const confirmDelete = async (): Promise<void> => {
  if (!deleteTarget.value) return;
  const target = deleteTarget.value;
  deleteOpen.value = false;
  try {
    await orgApi.deletePosition(target.id);
    showToast('Jabatan berhasil dihapus', 'success');
    await load();
  } catch (error) {
    showToast(error instanceof Error ? error.message : 'Gagal menghapus jabatan.', 'error');
  }
};
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
          <span>Kepegawaian</span>
          <span class="text-slate-300">&gt;</span>
          <span class="text-bmis-primary font-semibold">Master Jabatan</span>
        </nav>
        <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Master Jabatan</h1>
        <p class="text-slate-500 text-xs mb-0">Kelola jabatan, unit penempatan, dan aturan pemegangnya.</p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
        @click="openCreate"
      >
        <PlusCircle :size="14" />
        <span>Tambah Jabatan</span>
      </button>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Briefcase :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Jabatan</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ positions.length }} Jabatan
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Acuan penempatan pegawai dan aturan pemegang jabatan.</p>
          </div>
        </div>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <div class="relative min-w-[240px] max-w-sm flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari nama atau kode jabatan..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>

          <select
            v-model="unitFilter"
            aria-label="Filter unit"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="">Semua unit</option>
            <option v-for="unit in unitOptions" :key="unit.id" :value="unit.id">
              {{ unitPath(unit.id, units) }}
            </option>
          </select>

          <select
            v-model="typeFilter"
            aria-label="Filter jenis jabatan"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="ALL">Semua jenis</option>
            <option v-for="type in references?.positionTypes ?? []" :key="type.id" :value="type.id">
              {{ type.name }}
            </option>
          </select>

          <select
            v-model="statusFilter"
            aria-label="Filter status"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="ALL">Semua status</option>
            <option value="Aktif">Aktif</option>
            <option value="Nonaktif">Nonaktif</option>
          </select>

          <button
            v-if="isFiltering"
            type="button"
            class="px-2.5 py-1.5 rounded-lg text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
            @click="resetFilters"
          >
            Hapus filter
          </button>
        </div>

        <span class="text-xs text-slate-500 font-medium">
          Menampilkan {{ paginatedPositions.length }} dari {{ filteredPositions.length }} entri
        </span>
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
              <th class="px-5 py-3">Kode</th>
              <th class="px-5 py-3">Jabatan</th>
              <th class="px-5 py-3">Unit</th>
              <th class="px-5 py-3">Jenis</th>
              <th class="px-5 py-3">Eselon</th>
              <th class="px-5 py-3 text-center">Pemegang</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3 text-right w-24">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="8" class="px-5 py-8 text-center text-slate-400">
                Memuat data jabatan...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="position in paginatedPositions"
                :key="position.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 font-mono font-semibold text-slate-800">
                  {{ position.code }}
                </td>
                <td class="px-5 py-3.5 font-medium text-slate-900">
                  {{ position.name }}
                </td>
                <td class="px-5 py-3.5 text-slate-600">
                  {{ unitLabel(position.organizationUnitId) }}
                </td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-blue-50 text-bmis-primary border border-blue-200">
                    {{ position.positionTypeName }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ echelonLabel(position) }}</td>
                <td class="px-5 py-3.5 text-center">
                  <span class="inline-flex items-center justify-center min-w-6 h-6 px-1.5 rounded-md bg-slate-100 text-slate-700 font-semibold text-xs">
                    {{ position.holderCount }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <span
                    v-if="position.isActive"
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
                      :aria-label="`Ubah jabatan ${position.code}`"
                      @click="openEdit(position)"
                    >
                      <Pencil :size="15" />
                    </button>
                    <button
                      type="button"
                      class="p-1.5 text-slate-400 hover:text-rose-600 rounded-lg hover:bg-rose-50 transition-colors cursor-pointer"
                      :aria-label="`Hapus jabatan ${position.code}`"
                      @click="openDelete(position)"
                    >
                      <Trash2 :size="15" />
                    </button>
                  </div>
                </td>
              </tr>

              <tr v-if="paginatedPositions.length === 0">
                <td colspan="8" class="px-5 py-8 text-center text-slate-400">
                  {{ isFiltering
                    ? 'Data tidak ditemukan. Coba ubah kata kunci atau hapus filter.'
                    : 'Belum ada data jabatan. Tambahkan jabatan untuk mulai menempatkan pegawai.' }}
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
    </div>

    <FormModal
      :is-open="formOpen"
      :title="modalTitle"
      :submit-text="submitText"
      :is-submitting="formSubmitting"
      @submit="submitForm"
      @cancel="formOpen = false"
    >
      <FormField id="p-name" label="Nama Jabatan" required :error="formErrors.name">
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

      <FormField id="p-code" label="Kode Jabatan" required :error="formErrors.code">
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

      <FormField id="p-unit" label="Unit Organisasi" required :error="formErrors.organizationUnitId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.organizationUnitId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">Pilih unit</option>
            <option v-for="unit in unitOptions" :key="unit.id" :value="unit.id">
              {{ unitPath(unit.id, units) }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="p-type" label="Jenis Jabatan" required :error="formErrors.positionTypeId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.positionTypeId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">Pilih jenis</option>
            <option v-for="type in positionTypeOptions" :key="type.id" :value="type.id">
              {{ type.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="p-parent" label="Jabatan Atasan" :error="formErrors.parentPositionId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.parentPositionId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">— Tidak ada atasan —</option>
            <option v-for="position in parentOptions" :key="position.id" :value="position.id">
              {{ position.code }} — {{ position.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="p-ech" label="Eselon" :error="formErrors.echelonId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.echelonId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">— Tidak ada eselon —</option>
            <option v-for="echelon in echelonOptions" :key="echelon.id" :value="echelon.id">
              {{ echelon.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="p-level" label="Level Jabatan" :error="formErrors.levelLabel">
        <template #default="{ id }">
          <input
            :id="id"
            v-model="form.levelLabel"
            type="text"
            class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary"
          />
        </template>
      </FormField>

      <FormField id="p-desc" label="Deskripsi" class="sm:col-span-2">
        <template #default="{ id }">
          <textarea
            :id="id"
            v-model="form.description"
            rows="3"
            class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary"
          />
        </template>
      </FormField>

      <div class="sm:col-span-2 space-y-3">
        <ActiveToggle
          v-model="form.allowsMultipleHolders"
          label="Boleh Dipegang Banyak Pegawai"
          description="Nonaktifkan jika jabatan ini hanya boleh dipegang satu pegawai."
        />
        <ActiveToggle
          v-model="form.isActive"
          label="Jabatan aktif"
          description="Jabatan nonaktif tetap tersimpan tetapi tidak dipakai pada pilihan baru."
        />
      </div>
    </FormModal>

    <ConfirmDialog
      :is-open="deleteOpen"
      title="Hapus Jabatan?"
      :message="deleteMessage"
      confirm-text="Hapus"
      cancel-text="Batal"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="deleteOpen = false"
    />
  </div>
</template>
