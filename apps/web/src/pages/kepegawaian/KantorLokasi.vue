<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Building2, Pencil, PlusCircle, Search, Trash2 } from 'lucide-vue-next';
import FormModal from '../../components/kepegawaian/FormModal.vue';
import ActiveToggle from '../../components/kepegawaian/ActiveToggle.vue';
import FormField from '../../components/payroll/FormField.vue';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import { useToast } from '../../composables/useToast';
import { useOrgRegions } from '../../composables/useOrgRegions';
import { orgApi, OrgApiError } from '../../services/orgApi';
import { defaultProvinces, defaultVillages } from '../../data/organizationSeed';
import { withCurrentRef } from '../../utils/organization';
import { isPhone } from '../../utils/validators';
import type { Office, OfficeInput, OrgReferences } from '../../types/organization';

const { showToast } = useToast();
const { cities, districts, villages, selectProvince, selectCity, selectDistrict, loadChain } =
  useOrgRegions();

const offices = ref<Office[]>([]);
const references = ref<OrgReferences | null>(null);
const loading = ref(true);
const loadError = ref('');
const searchQuery = ref('');
const typeFilter = ref('ALL');

const load = async (): Promise<void> => {
  loading.value = true;
  loadError.value = '';
  try {
    const [officeRows, orgReferences] = await Promise.all([
      orgApi.listOffices(),
      orgApi.getOrgReferences(),
    ]);
    offices.value = officeRows;
    references.value = orgReferences;
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : 'Gagal memuat data kantor.';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  void load();
});

const filteredOffices = computed(() => {
  const query = searchQuery.value.trim().toLowerCase();
  return offices.value.filter((office) => {
    const matchSearch =
      !query ||
      office.name.toLowerCase().includes(query) ||
      office.code.toLowerCase().includes(query) ||
      office.cityName.toLowerCase().includes(query);
    const matchType = typeFilter.value === 'ALL' || office.officeTypeId === typeFilter.value;
    return matchSearch && matchType;
  });
});

const isFiltering = computed(
  () => searchQuery.value.trim() !== '' || typeFilter.value !== 'ALL',
);

const resetFilters = (): void => {
  searchQuery.value = '';
  typeFilter.value = 'ALL';
};

const mode = ref<'create' | 'edit'>('create');
const editingId = ref<string | null>(null);
const formOpen = ref(false);
const formSubmitting = ref(false);
const formErrors = ref<Record<string, string>>({});
const form = ref<OfficeInput>({
  officeTypeId: '',
  parentOfficeId: '',
  code: '',
  name: '',
  addressLine: '',
  provinceId: '',
  cityId: '',
  districtId: '',
  villageId: '',
  phoneNumber: '',
  isActive: true,
});

const modalTitle = computed(() => (mode.value === 'edit' ? 'Ubah Kantor' : 'Tambah Kantor'));
const submitText = computed(() => (mode.value === 'edit' ? 'Simpan Perubahan' : 'Simpan'));

const parentOptions = computed(() =>
  offices.value
    .filter(
      (office) =>
        office.id !== editingId.value &&
        (office.isActive || office.id === form.value.parentOfficeId),
    )
    .sort((a, b) => a.name.localeCompare(b.name, 'id')),
);

const currentOffice = computed(
  () => offices.value.find((office) => office.id === editingId.value) ?? null,
);

const officeTypeOptions = computed(() =>
  withCurrentRef(
    references.value?.officeTypes ?? [],
    form.value.officeTypeId,
    currentOffice.value?.officeTypeName ?? '',
  ),
);

const postalCode = computed(
  () => defaultVillages.find((village) => village.id === form.value.villageId)?.postalCode ?? '-',
);

const openCreate = (): void => {
  mode.value = 'create';
  editingId.value = null;
  form.value = {
    officeTypeId: '',
    parentOfficeId: '',
    code: '',
    name: '',
    addressLine: '',
    provinceId: '',
    cityId: '',
    districtId: '',
    villageId: '',
    phoneNumber: '',
    isActive: true,
  };
  selectProvince('');
  formErrors.value = {};
  formOpen.value = true;
};

const openEdit = (office: Office): void => {
  mode.value = 'edit';
  editingId.value = office.id;
  form.value = {
    officeTypeId: office.officeTypeId,
    parentOfficeId: office.parentOfficeId,
    code: office.code,
    name: office.name,
    addressLine: office.addressLine,
    provinceId: office.provinceId,
    cityId: office.cityId,
    districtId: office.districtId,
    villageId: office.villageId,
    phoneNumber: office.phoneNumber,
    isActive: office.isActive,
  };
  loadChain(office.provinceId, office.cityId, office.districtId);
  formErrors.value = {};
  formOpen.value = true;
};

const onProvince = (event: Event): void => {
  const value = (event.target as HTMLSelectElement).value;
  form.value.provinceId = value;
  form.value.cityId = '';
  form.value.districtId = '';
  form.value.villageId = '';
  selectProvince(value);
};

const onCity = (event: Event): void => {
  const value = (event.target as HTMLSelectElement).value;
  form.value.cityId = value;
  form.value.districtId = '';
  form.value.villageId = '';
  selectCity(value);
};

const onDistrict = (event: Event): void => {
  const value = (event.target as HTMLSelectElement).value;
  form.value.districtId = value;
  form.value.villageId = '';
  selectDistrict(value);
};

const validateForm = (): boolean => {
  const errors: Record<string, string> = {};
  if (!form.value.name.trim()) errors.name = 'Nama kantor wajib diisi.';
  if (!form.value.code.trim()) errors.code = 'Kode kantor wajib diisi.';
  if (!form.value.officeTypeId) errors.officeTypeId = 'Jenis kantor tidak valid.';
  if (!form.value.addressLine.trim()) errors.addressLine = 'Alamat wajib diisi.';
  if (!form.value.provinceId) errors.provinceId = 'Provinsi wajib dipilih.';
  if (!form.value.cityId) errors.cityId = 'Kota/kabupaten wajib dipilih.';
  if (form.value.phoneNumber.trim() && !isPhone(form.value.phoneNumber)) {
    errors.phoneNumber = 'Nomor telepon harus berupa angka, 10-15 digit.';
  }
  formErrors.value = errors;
  return Object.keys(errors).length === 0;
};

const submitForm = async (): Promise<void> => {
  if (!validateForm()) return;
  formSubmitting.value = true;
  try {
    const editing = mode.value === 'edit';
    await orgApi.saveOffice(form.value, editing ? editingId.value ?? undefined : undefined);
    showToast(
      editing ? 'Data kantor berhasil diperbarui' : 'Kantor berhasil ditambahkan',
      'success',
    );
    formOpen.value = false;
    await load();
  } catch (error) {
    if (error instanceof OrgApiError) {
      formErrors.value = error.fieldErrors;
      showToast(error.message, 'error');
    } else {
      showToast(error instanceof Error ? error.message : 'Gagal menyimpan kantor.', 'error');
    }
  } finally {
    formSubmitting.value = false;
  }
};

const deleteOpen = ref(false);
const deleteTarget = ref<Office | null>(null);
const deleteMessage = computed(() =>
  deleteTarget.value
    ? `Kantor "${deleteTarget.value.name}" akan dihapus. Data historis tetap tersimpan.`
    : '',
);

const openDelete = (office: Office): void => {
  deleteTarget.value = office;
  deleteOpen.value = true;
};

const confirmDelete = async (): Promise<void> => {
  if (!deleteTarget.value) return;
  const target = deleteTarget.value;
  deleteOpen.value = false;
  try {
    await orgApi.deleteOffice(target.id);
    showToast('Kantor berhasil dihapus', 'success');
    await load();
  } catch (error) {
    showToast(error instanceof Error ? error.message : 'Gagal menghapus kantor.', 'error');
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
          <span class="text-bmis-primary font-semibold">Kantor &amp; Lokasi</span>
        </nav>
        <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Kantor &amp; Lokasi</h1>
        <p class="text-slate-500 text-xs mb-0">Kelola kantor, alamat, dan wilayah operasional.</p>
      </div>

      <button
        type="button"
        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
        @click="openCreate"
      >
        <PlusCircle :size="14" />
        <span>Tambah Kantor</span>
      </button>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Building2 :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Kantor &amp; Lokasi</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ offices.length }} Kantor
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Titik operasional dan alamat resmi perusahaan.</p>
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
              placeholder="Cari nama, kode, atau kota kantor..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>

          <select
            v-model="typeFilter"
            aria-label="Filter jenis kantor"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="ALL">Semua jenis</option>
            <option v-for="type in references?.officeTypes ?? []" :key="type.id" :value="type.id">
              {{ type.name }}
            </option>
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
          Menampilkan {{ filteredOffices.length }} dari {{ offices.length }} entri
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
              <th class="px-5 py-3">Nama Kantor</th>
              <th class="px-5 py-3">Jenis</th>
              <th class="px-5 py-3">Kota/Kabupaten</th>
              <th class="px-5 py-3 text-center">Pegawai</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3 text-right w-24">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="7" class="px-5 py-8 text-center text-slate-400">
                Memuat data kantor...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="office in filteredOffices"
                :key="office.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 font-mono font-semibold text-slate-800">
                  {{ office.code }}
                </td>
                <td class="px-5 py-3.5">
                  <p class="font-medium text-slate-900">{{ office.name }}</p>
                  <p class="text-[10px] text-slate-400 mt-0.5">{{ office.addressLine }}</p>
                </td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-blue-50 text-bmis-primary border border-blue-200">
                    {{ office.officeTypeName }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ office.cityName }}</td>
                <td class="px-5 py-3.5 text-center">
                  <span class="inline-flex items-center justify-center min-w-6 h-6 px-1.5 rounded-md bg-slate-100 text-slate-700 font-semibold text-xs">
                    {{ office.employeeCount }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <span
                    v-if="office.isActive"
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
                      :aria-label="`Ubah kantor ${office.code}`"
                      @click="openEdit(office)"
                    >
                      <Pencil :size="15" />
                    </button>
                    <button
                      type="button"
                      class="p-1.5 text-slate-400 hover:text-rose-600 rounded-lg hover:bg-rose-50 transition-colors cursor-pointer"
                      :aria-label="`Hapus kantor ${office.code}`"
                      @click="openDelete(office)"
                    >
                      <Trash2 :size="15" />
                    </button>
                  </div>
                </td>
              </tr>

              <tr v-if="filteredOffices.length === 0">
                <td colspan="7" class="px-5 py-8 text-center text-slate-400">
                  {{ isFiltering
                    ? 'Data tidak ditemukan. Coba ubah kata kunci atau hapus filter.'
                    : 'Belum ada data kantor. Tambahkan kantor untuk mulai menempatkan pegawai.' }}
                </td>
              </tr>
            </template>
          </tbody>
        </table>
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
      <FormField id="o-name" label="Nama Kantor" required :error="formErrors.name">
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

      <FormField id="o-code" label="Kode Kantor" required :error="formErrors.code">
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

      <FormField id="o-type" label="Jenis Kantor" required :error="formErrors.officeTypeId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.officeTypeId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">Pilih jenis kantor</option>
            <option v-for="type in officeTypeOptions" :key="type.id" :value="type.id">
              {{ type.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="o-parent" label="Kantor Induk" :error="formErrors.parentOfficeId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.parentOfficeId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          >
            <option value="">— Tidak ada induk —</option>
            <option v-for="office in parentOptions" :key="office.id" :value="office.id">
              {{ office.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="o-addr" label="Alamat" required :error="formErrors.addressLine" class="sm:col-span-2">
        <template #default="{ id, hasError }">
          <textarea
            :id="id"
            v-model="form.addressLine"
            rows="2"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField id="o-prov" label="Provinsi" required :error="formErrors.provinceId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            :value="form.provinceId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
            @change="onProvince"
          >
            <option value="">Pilih provinsi</option>
            <option v-for="province in defaultProvinces" :key="province.id" :value="province.id">
              {{ province.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="o-city" label="Kota/Kabupaten" required :error="formErrors.cityId">
        <template #default="{ id, hasError }">
          <select
            :id="id"
            :value="form.cityId"
            :disabled="!form.provinceId"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer disabled:bg-slate-50 disabled:text-slate-400 disabled:cursor-not-allowed"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
            @change="onCity"
          >
            <option value="">Pilih kota/kabupaten</option>
            <option v-for="city in cities" :key="city.id" :value="city.id">{{ city.name }}</option>
          </select>
        </template>
      </FormField>

      <FormField id="o-dist" label="Kecamatan">
        <template #default="{ id }">
          <select
            :id="id"
            :value="form.districtId"
            :disabled="!form.cityId"
            class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer disabled:bg-slate-50 disabled:text-slate-400 disabled:cursor-not-allowed"
            @change="onDistrict"
          >
            <option value="">Pilih kecamatan</option>
            <option v-for="district in districts" :key="district.id" :value="district.id">
              {{ district.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="o-vil" label="Kelurahan/Desa">
        <template #default="{ id }">
          <select
            :id="id"
            v-model="form.villageId"
            :disabled="!form.districtId"
            class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary cursor-pointer disabled:bg-slate-50 disabled:text-slate-400 disabled:cursor-not-allowed"
          >
            <option value="">Pilih kelurahan/desa</option>
            <option v-for="village in villages" :key="village.id" :value="village.id">
              {{ village.name }}
            </option>
          </select>
        </template>
      </FormField>

      <FormField id="o-postal" label="Kode Pos">
        <template #default="{ id }">
          <input
            :id="id"
            :value="postalCode"
            type="text"
            disabled
            class="w-full px-3 py-2 text-xs bg-slate-50 border border-slate-200 rounded-lg text-slate-500"
          />
        </template>
      </FormField>

      <FormField id="o-phone" label="Nomor Telepon" :error="formErrors.phoneNumber">
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.phoneNumber"
            type="text"
            class="w-full px-3 py-2 text-xs bg-white border rounded-lg focus:outline-none focus:border-bmis-primary"
            :class="hasError ? 'border-rose-300' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <div class="sm:col-span-2">
        <ActiveToggle
          v-model="form.isActive"
          label="Kantor aktif"
          description="Kantor nonaktif tetap tersimpan tetapi tidak dipakai pada pilihan baru."
        />
      </div>
    </FormModal>

    <ConfirmDialog
      :is-open="deleteOpen"
      title="Hapus Kantor?"
      :message="deleteMessage"
      confirm-text="Hapus"
      cancel-text="Batal"
      :danger="true"
      @confirm="confirmDelete"
      @cancel="deleteOpen = false"
    />
  </div>
</template>
