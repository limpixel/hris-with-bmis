<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Network, Pencil, PlusCircle, Trash2 } from 'lucide-vue-next';
import FormModal from '../../components/kepegawaian/FormModal.vue';
import ActiveToggle from '../../components/kepegawaian/ActiveToggle.vue';
import UnitTreeNode from '../../components/kepegawaian/UnitTreeNode.vue';
import FormField from '../../components/payroll/FormField.vue';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import { useToast } from '../../composables/useToast';
import { orgApi, OrgApiError } from '../../services/orgApi';
import { buildUnitTree, descendantIds, unitPath, withCurrentRef } from '../../utils/organization';
import type { OrgReferences, OrgUnit, OrgUnitInput, Position } from '../../types/organization';

const { showToast } = useToast();

const units = ref<OrgUnit[]>([]);
const positions = ref<Position[]>([]);
const references = ref<OrgReferences | null>(null);
const loading = ref(true);
const loadError = ref('');
const selectedId = ref<string | null>(null);

const tree = computed(() => buildUnitTree(units.value));
const selected = computed(() => units.value.find((unit) => unit.id === selectedId.value) ?? null);
const selectedPositions = computed(() =>
  positions.value
    .filter((position) => position.organizationUnitId === selectedId.value)
    .sort((a, b) => a.name.localeCompare(b.name, 'id')),
);
const selectedPath = computed(() => (selected.value ? unitPath(selected.value.id, units.value) : ''));
const selectedParent = computed(() =>
  selected.value?.parentUnitId
    ? units.value.find((unit) => unit.id === selected.value?.parentUnitId) ?? null
    : null,
);

const load = async (preferredId: string | null = selectedId.value): Promise<void> => {
  loading.value = true;
  loadError.value = '';
  try {
    const [unitRows, positionRows, orgReferences] = await Promise.all([
      orgApi.listUnits(),
      orgApi.listPositions(),
      orgApi.getOrgReferences(),
    ]);
    units.value = unitRows;
    positions.value = positionRows;
    references.value = orgReferences;
    selectedId.value =
      preferredId && unitRows.some((unit) => unit.id === preferredId)
        ? preferredId
        : buildUnitTree(unitRows)[0]?.id ?? null;
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : 'Gagal memuat struktur organisasi.';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  void load();
});

const mode = ref<'create' | 'edit'>('create');
const formOpen = ref(false);
const formSubmitting = ref(false);
const formErrors = ref<Record<string, string>>({});
const form = ref<OrgUnitInput>({
  parentUnitId: '',
  unitTypeId: '',
  code: '',
  name: '',
  description: '',
  isActive: true,
});

const modalTitle = computed(() => {
  if (mode.value === 'edit') return 'Ubah Unit Organisasi';
  return form.value.parentUnitId ? 'Tambah Subunit' : 'Tambah Unit Organisasi';
});
const submitText = computed(() => (mode.value === 'edit' ? 'Simpan Perubahan' : 'Simpan'));

const parentOptions = computed(() => {
  const excluded =
    mode.value === 'edit' && selected.value
      ? descendantIds(units.value, selected.value.id)
      : new Set<string>();
  return units.value
    .filter((unit) => !excluded.has(unit.id) && (unit.isActive || unit.id === form.value.parentUnitId))
    .sort((a, b) => unitPath(a.id, units.value).localeCompare(unitPath(b.id, units.value), 'id'));
});

const unitTypeOptions = computed(() =>
  withCurrentRef(
    references.value?.unitTypes ?? [],
    form.value.unitTypeId,
    selected.value?.unitTypeName ?? '',
  ),
);

const previewPath = computed(() => {
  const name = form.value.name.trim() || 'Nama unit';
  const parent = form.value.parentUnitId
    ? units.value.find((unit) => unit.id === form.value.parentUnitId)
    : null;
  return parent ? `${unitPath(parent.id, units.value)} / ${name}` : name;
});

const openCreate = (parentId = ''): void => {
  mode.value = 'create';
  form.value = {
    parentUnitId: parentId,
    unitTypeId: '',
    code: '',
    name: '',
    description: '',
    isActive: true,
  };
  formErrors.value = {};
  formOpen.value = true;
};

const openEdit = (): void => {
  if (!selected.value) return;
  mode.value = 'edit';
  form.value = {
    parentUnitId: selected.value.parentUnitId ?? '',
    unitTypeId: selected.value.unitTypeId,
    code: selected.value.code,
    name: selected.value.name,
    description: selected.value.description,
    isActive: selected.value.isActive,
  };
  formErrors.value = {};
  formOpen.value = true;
};

const validateForm = (): boolean => {
  const errors: Record<string, string> = {};
  if (!form.value.name.trim()) errors.name = 'Nama unit wajib diisi.';
  if (!form.value.code.trim()) errors.code = 'Kode unit wajib diisi.';
  if (!form.value.unitTypeId) errors.unitTypeId = 'Jenis unit tidak valid.';
  formErrors.value = errors;
  return Object.keys(errors).length === 0;
};

const submitForm = async (): Promise<void> => {
  if (!validateForm()) return;
  formSubmitting.value = true;
  try {
    const editing = mode.value === 'edit';
    await orgApi.saveUnit({ ...form.value }, editing ? selectedId.value ?? undefined : undefined);
    showToast(
      editing ? 'Data unit berhasil diperbarui' : 'Unit berhasil ditambahkan',
      'success',
    );
    formOpen.value = false;
    await load(selectedId.value);
  } catch (error) {
    if (error instanceof OrgApiError) {
      formErrors.value = error.fieldErrors;
      showToast(error.message, 'error');
    } else {
      showToast(error instanceof Error ? error.message : 'Gagal menyimpan unit.', 'error');
    }
  } finally {
    formSubmitting.value = false;
  }
};

const deleteOpen = ref(false);
const deleteMessage = computed(() =>
  selected.value
    ? `Unit "${selected.value.name}" akan dihapus. Data historis tetap tersimpan.`
    : '',
);

const openDelete = (): void => {
  if (!selected.value) return;
  deleteOpen.value = true;
};

const confirmDelete = async (): Promise<void> => {
  if (!selected.value) return;
  const target = selected.value;
  deleteOpen.value = false;
  try {
    await orgApi.deleteUnit(target.id);
    showToast('Unit berhasil dihapus', 'success');
    await load(target.parentUnitId);
  } catch (error) {
    showToast(error instanceof Error ? error.message : 'Gagal menghapus unit.', 'error');
  }
};
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Struktur Unit</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Struktur Unit</h1>
      <p class="text-slate-500 text-xs mb-0">Susun hierarki unit organisasi dan jabatan di dalamnya.</p>
    </div>

    <div
      v-if="loading"
      class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]"
      aria-label="Memuat struktur unit"
    >
      <div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-3">
        <div class="h-5 w-40 rounded bg-slate-100 animate-pulse"></div>
        <div class="h-10 rounded-lg bg-slate-100 animate-pulse"></div>
        <div class="h-10 rounded-lg bg-slate-100 animate-pulse"></div>
        <div class="h-10 rounded-lg bg-slate-100 animate-pulse"></div>
      </div>
      <div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-3">
        <div class="h-5 w-56 rounded bg-slate-100 animate-pulse"></div>
        <div class="h-4 w-40 rounded bg-slate-100 animate-pulse"></div>
        <div class="h-20 rounded-lg bg-slate-100 animate-pulse"></div>
      </div>
    </div>

    <div
      v-else-if="loadError"
      role="alert"
      class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-700"
    >
      {{ loadError }}
    </div>

    <div
      v-else
      class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)] items-start"
    >
      <section class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
        <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
              <Network :size="18" />
            </div>
            <div>
              <h2 class="text-sm font-bold text-slate-800">Struktur Organisasi</h2>
              <p class="text-[11px] text-slate-400 mt-0.5">{{ units.length }} unit terdaftar</p>
            </div>
          </div>
          <button
            type="button"
            class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
            @click="openCreate()"
          >
            <PlusCircle :size="14" />
            <span>Tambah Unit</span>
          </button>
        </div>

        <div class="p-4">
          <ul
            v-if="tree.length"
            role="tree"
            aria-label="Struktur unit organisasi"
            class="space-y-0.5"
          >
            <UnitTreeNode
              v-for="node in tree"
              :key="node.id"
              :node="node"
              :selected-id="selectedId"
              @select="selectedId = $event"
            />
          </ul>
          <p v-else class="text-xs text-slate-400 py-6 text-center">
            Belum ada unit organisasi. Tambahkan unit tingkat atas untuk memulai.
          </p>
        </div>
      </section>

      <section
        v-if="selected"
        data-testid="unit-detail"
        class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden"
      >
        <div class="p-5 border-b border-slate-100 space-y-3">
          <p class="text-[11px] font-medium text-slate-400">{{ selectedPath }}</p>
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="flex items-center gap-2.5">
              <h2 class="text-lg font-bold text-slate-900">{{ selected.name }}</h2>
              <span
                v-if="selected.isActive"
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
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
                @click="openCreate(selected.id)"
              >
                <PlusCircle :size="13" />
                <span>Tambah Subunit</span>
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-slate-200 text-xs font-semibold text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer"
                @click="openEdit"
              >
                <Pencil :size="13" />
                <span>Ubah</span>
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-rose-200 text-xs font-semibold text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                @click="openDelete"
              >
                <Trash2 :size="13" />
                <span>Hapus</span>
              </button>
            </div>
          </div>
        </div>

        <div class="p-5 space-y-6">
          <dl class="grid gap-4 sm:grid-cols-2">
            <div>
              <dt class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Kode</dt>
              <dd class="mt-1 text-xs font-mono font-semibold text-slate-800">{{ selected.code }}</dd>
            </div>
            <div>
              <dt class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Jenis Unit</dt>
              <dd class="mt-1 text-xs font-medium text-slate-800">{{ selected.unitTypeName }}</dd>
            </div>
            <div>
              <dt class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Unit Induk</dt>
              <dd class="mt-1 text-xs font-medium text-slate-800">{{ selectedParent?.name ?? '—' }}</dd>
            </div>
            <div>
              <dt class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Subunit</dt>
              <dd class="mt-1 text-xs font-medium text-slate-800">{{ selected.childCount }}</dd>
            </div>
            <div class="sm:col-span-2">
              <dt class="text-[10px] font-bold uppercase tracking-wider text-slate-400">Deskripsi</dt>
              <dd class="mt-1 text-xs text-slate-600">{{ selected.description || '—' }}</dd>
            </div>
          </dl>

          <div class="border-t border-slate-100 pt-5">
            <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
              <h3 class="text-xs font-bold text-slate-800">
                Jabatan di unit ini ({{ selectedPositions.length }})
              </h3>
              <router-link
                :to="{ path: '/kepegawaian/jabatan', query: { unit: selected.id } }"
                class="text-[11px] font-semibold text-bmis-primary hover:underline"
              >
                Kelola jabatan
              </router-link>
            </div>

            <ul v-if="selectedPositions.length" class="divide-y divide-slate-100">
              <li
                v-for="position in selectedPositions"
                :key="position.id"
                class="py-2.5 flex items-center justify-between gap-3"
              >
                <div class="min-w-0">
                  <p class="text-xs font-semibold text-slate-800 truncate">{{ position.name }}</p>
                  <p class="text-[10px] text-slate-400">{{ position.positionTypeName }}</p>
                </div>
                <span class="shrink-0 text-[10px] font-semibold text-slate-500">
                  {{ position.holderCount }} pemegang
                </span>
              </li>
            </ul>
            <p v-else class="text-xs text-slate-400 py-3">
              Belum ada jabatan di unit ini.
            </p>
          </div>
        </div>
      </section>

      <section
        v-else
        class="bg-white rounded-2xl border border-slate-200 shadow-xs p-8 text-center text-xs text-slate-400"
      >
        Pilih unit pada struktur organisasi untuk melihat detailnya.
      </section>
    </div>

    <FormModal
      :is-open="formOpen"
      :title="modalTitle"
      :submit-text="submitText"
      :is-submitting="formSubmitting"
      @submit="submitForm"
      @cancel="formOpen = false"
    >
      <FormField id="u-name" label="Nama Unit" required :error="formErrors.name">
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

      <FormField id="u-code" label="Kode Unit" required :error="formErrors.code">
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

      <FormField id="u-type" label="Jenis Unit" required :error="formErrors.unitTypeId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.unitTypeId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">Pilih jenis unit</option>
            <option v-for="type in unitTypeOptions" :key="type.id" :value="type.id">
              {{ type.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="u-parent" label="Unit Induk" :error="formErrors.parentUnitId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.parentUnitId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">— Tidak ada induk —</option>
            <option v-for="unit in parentOptions" :key="unit.id" :value="unit.id">
              {{ unitPath(unit.id, units) }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="u-desc" label="Deskripsi" class="sm:col-span-2">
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
          label="Unit aktif"
          description="Unit nonaktif tetap tersimpan tetapi tidak dipakai pada pilihan baru."
        />
      </div>

      <p class="sm:col-span-2 text-[11px] text-slate-400">
        Pratinjau hierarki: <span class="font-semibold text-slate-600">{{ previewPath }}</span>
      </p>
    </FormModal>

    <ConfirmDialog
      :is-open="deleteOpen"
      title="Hapus Unit Organisasi?"
      :message="deleteMessage"
      confirm-text="Hapus"
      cancel-text="Batal"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="deleteOpen = false"
    />
  </div>
</template>
