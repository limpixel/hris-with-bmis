<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import ProfileHeaderCard from '../../components/kepegawaian/ProfileHeaderCard.vue';
import ProfileInfoCard from '../../components/kepegawaian/ProfileInfoCard.vue';
import { useAuth } from '../../composables/useAuth';
import {
  GENDER_LABEL,
  MARITAL_LABEL,
  RELATIONSHIP_LABEL,
  USER_STATUS_LABEL,
  label,
} from '../../data/employeeOptions';
import { employeeApi } from '../../services/employeeApi';
import type { Assignment, EmployeeDetail } from '../../types/employee';
import {
  displayAssignment,
  formatDate,
  formatLongDate,
  maskLast4,
  orDash,
} from '../../utils/employee';
import { todayIso } from '../../utils/organization';

type ProfileTab = 'data' | 'jabatan' | 'pendidikan' | 'keluarga' | 'rekening';

const tabs: { key: ProfileTab; label: string }[] = [
  { key: 'data', label: 'Data Pegawai' },
  { key: 'jabatan', label: 'Riwayat Jabatan/Pekerjaan' },
  { key: 'pendidikan', label: 'Riwayat Pendidikan' },
  { key: 'keluarga', label: 'Data Keluarga' },
  { key: 'rekening', label: 'Rekening Bank' },
];

const route = useRoute();
const router = useRouter();
const { currentUser, isAdmin, refreshUser } = useAuth();

const employee = ref<EmployeeDetail | null>(null);
const loading = ref(true);
const error = ref('');

const load = async (): Promise<void> => {
  loading.value = true;
  error.value = '';
  employee.value = null;
  try {
    // The session lives in one module-level ref. Re-read it so a demo switch or
    // a logout/login in this tab can never leave another account's data on screen.
    refreshUser();
    const user = currentUser.value;
    if (!user) return;
    employee.value = await employeeApi.getEmployeeForUser({
      id: user.id,
      nama: user.nama,
      email: user.email,
      nip: user.nip,
    });
  } catch {
    error.value = 'Data profil gagal dimuat.';
  } finally {
    loading.value = false;
  }
};

onMounted(() => {
  void load();
});

const activeTab = computed<ProfileTab>(() => {
  const tab = route.query.tab;
  if (typeof tab === 'string' && tabs.some((item) => item.key === tab)) {
    return tab as ProfileTab;
  }
  return 'data';
});

const selectTab = (key: ProfileTab): void => {
  void router.replace({ query: { ...route.query, tab: key } });
};

const breadcrumbParent = computed(() => (isAdmin.value ? 'Kepegawaian' : 'Pegawai'));
const person = computed(() => employee.value?.person ?? null);
const currentAssignment = computed(() =>
  employee.value ? displayAssignment(employee.value.assignments) : null,
);
const placements = computed(() => employee.value?.assignments ?? []);
const workHistories = computed(() => employee.value?.workHistories ?? []);
const educations = computed(() => employee.value?.educations ?? []);
const familyMembers = computed(() => employee.value?.family ?? []);
const banks = computed(() => employee.value?.banks ?? []);

const identifier = (typeName: string) =>
  employee.value?.identifiers.find((item) => item.typeName === typeName);

const identityFields = computed(() => {
  const row = person.value;
  if (!row) return [];
  return [
    { label: 'Nama Lengkap', value: row.fullName },
    { label: 'NIK', value: maskLast4(identifier('NIK')?.last4 ?? '') },
    { label: 'NPWP', value: maskLast4(identifier('NPWP')?.last4 ?? '') },
    { label: 'NIP', value: maskLast4(identifier('NIP')?.last4 ?? '') },
    { label: 'Jenis Kelamin', value: label(GENDER_LABEL, row.gender) },
    { label: 'Agama', value: orDash(row.religionName) },
    { label: 'Golongan Darah', value: orDash(row.bloodType) },
    { label: 'Status Pernikahan', value: label(MARITAL_LABEL, row.maritalStatus) },
    { label: 'Tanggal Lahir', value: formatLongDate(row.birthDate) },
  ];
});

const contactFields = computed(() => {
  const row = person.value;
  if (!row) return [];
  return [
    { label: 'Email Pribadi', value: orDash(row.personalEmail) },
    { label: 'Email Kantor', value: orDash(employee.value?.workEmail ?? '') },
    { label: 'Telepon Pribadi', value: orDash(row.phoneNumber) },
    { label: 'Telepon Kantor', value: orDash(employee.value?.workPhone ?? '') },
  ];
});

const addressFields = computed(() => {
  const row = person.value;
  if (!row) return [];
  return [
    { label: 'Alamat', value: orDash(row.addressLine), wide: true },
    { label: 'Provinsi', value: orDash(row.provinceName) },
    { label: 'Kota/Kabupaten', value: orDash(row.cityName) },
    { label: 'Kecamatan', value: orDash(row.districtName) },
    { label: 'Kelurahan/Desa', value: orDash(row.villageName) },
    { label: 'Kode Pos', value: orDash(row.postalCode) },
  ];
});

const positionFields = computed(() => {
  const assignment = currentAssignment.value;
  return [
    { label: 'Jabatan', value: assignment?.positionName ?? '-' },
    { label: 'Unit Kerja', value: assignment?.unitName ?? '-' },
    { label: 'Unit Induk', value: assignment?.parentUnitName || '-' },
    { label: 'Kantor', value: assignment?.officeName ?? '-' },
    { label: 'Atasan Langsung', value: assignment?.reportsToName || '-' },
    { label: 'Berlaku Sejak', value: assignment ? formatLongDate(assignment.validFrom) : '-' },
  ];
});

const employmentFields = computed(() => {
  const row = employee.value;
  if (!row) return [];
  return [
    { label: 'Nomor Pegawai', value: row.employeeNumber },
    { label: 'Jenis Kepegawaian', value: row.employmentType.name },
    { label: 'Status Kepegawaian', value: row.employmentStatus.name },
    { label: 'Tanggal Bergabung', value: formatLongDate(row.startDate) },
    { label: 'Tanggal Selesai', value: row.endDate ? formatLongDate(row.endDate) : '-' },
    {
      label: 'Status Akun',
      value: row.accountStatus ? USER_STATUS_LABEL[row.accountStatus] : 'Belum Diundang',
    },
  ];
});

const assignmentActive = (assignment: Assignment): boolean => {
  const today = todayIso();
  return (
    (!assignment.validFrom || assignment.validFrom <= today) &&
    (!assignment.validTo || assignment.validTo >= today)
  );
};

const period = (start: string, end: string): string =>
  `${formatDate(start)} - ${end ? formatDate(end) : 'Sekarang'}`;
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>{{ breadcrumbParent }}</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Profil Saya</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Profil Saya</h1>
      <p class="text-slate-500 text-xs mb-0">Data kepegawaian dan penempatan Anda saat ini.</p>
    </div>

    <div v-if="loading" class="space-y-4" aria-label="Memuat profil">
      <div class="h-32 rounded-2xl bg-slate-100 animate-pulse"></div>
      <div class="h-10 w-80 rounded-xl bg-slate-100 animate-pulse"></div>
      <div class="h-64 rounded-2xl bg-slate-100 animate-pulse"></div>
    </div>

    <div
      v-else-if="error"
      role="alert"
      class="bg-rose-50 border border-rose-200 rounded-2xl px-5 py-4 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700"
    >
      <span>Data profil gagal dimuat.</span>
      <button
        type="button"
        class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
        @click="load"
      >
        Coba lagi
      </button>
    </div>

    <div
      v-else-if="!employee"
      class="bg-white rounded-2xl border border-slate-200 shadow-xs px-6 py-10 text-center"
    >
      <h2 class="text-sm font-bold text-slate-800">Data pegawai belum tertaut</h2>
      <p class="text-xs text-slate-500 mt-1 max-w-md mx-auto">
        Akun Anda belum terhubung dengan data pegawai. Hubungi admin kepegawaian untuk menautkan
        akun sebelum membuka profil.
      </p>
    </div>

    <template v-else>
      <ProfileHeaderCard :employee="employee" />

      <div class="border-b border-slate-200">
        <div class="flex flex-wrap gap-1" role="tablist" aria-label="Tab profil pegawai">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="px-3 py-2 text-xs font-semibold rounded-t-lg border-b-2 -mb-px transition-colors cursor-pointer"
            :class="
              activeTab === tab.key
                ? 'border-bmis-primary text-bmis-primary bg-blue-50/50'
                : 'border-transparent text-slate-500 hover:text-bmis-primary hover:bg-slate-50'
            "
            @click="selectTab(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <div
        v-if="activeTab === 'data'"
        role="tabpanel"
        aria-label="Data Pegawai"
        class="grid grid-cols-1 xl:grid-cols-2 gap-4"
      >
        <ProfileInfoCard title="Identitas Diri" :fields="identityFields" />
        <ProfileInfoCard title="Kontak" :fields="contactFields" />
        <ProfileInfoCard title="Alamat" :fields="addressFields" />
        <ProfileInfoCard title="Jabatan & Unit Kerja" :fields="positionFields" />
        <ProfileInfoCard title="Status Kepegawaian" :fields="employmentFields" />
      </div>

      <div v-else-if="activeTab === 'jabatan'" role="tabpanel" aria-label="Riwayat Jabatan/Pekerjaan" class="space-y-4">
        <section class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
          <div class="px-5 py-4 border-b border-slate-100">
            <h2 class="text-sm font-bold text-slate-800">Riwayat Penempatan</h2>
            <p class="text-xs text-slate-400 mt-0.5">Jabatan, unit, dan kantor yang pernah dan sedang Anda tempati.</p>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead>
                <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
                  <th class="px-5 py-3">Jabatan</th>
                  <th class="px-5 py-3">Unit Kerja</th>
                  <th class="px-5 py-3">Kantor</th>
                  <th class="px-5 py-3">Periode</th>
                  <th class="px-5 py-3">Status</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="assignment in placements" :key="assignment.id">
                  <td class="px-5 py-3.5 font-medium text-slate-900">{{ assignment.positionName }}</td>
                  <td class="px-5 py-3.5 text-slate-600">
                    {{ assignment.parentUnitName ? `${assignment.parentUnitName} / ${assignment.unitName}` : assignment.unitName }}
                  </td>
                  <td class="px-5 py-3.5 text-slate-600">{{ assignment.officeName }}</td>
                  <td class="px-5 py-3.5 text-slate-600">{{ period(assignment.validFrom, assignment.validTo) }}</td>
                  <td class="px-5 py-3.5">
                    <span
                      class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border"
                      :class="
                        assignmentActive(assignment)
                          ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                          : 'bg-slate-100 text-slate-600 border-slate-200'
                      "
                    >
                      {{ assignmentActive(assignment) ? 'Aktif' : 'Selesai' }}
                    </span>
                  </td>
                </tr>
                <tr v-if="placements.length === 0">
                  <td colspan="5" class="px-5 py-8 text-center text-slate-400">
                    Belum ada riwayat penempatan.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
          <div class="px-5 py-4 border-b border-slate-100">
            <h2 class="text-sm font-bold text-slate-800">Riwayat Pekerjaan Sebelumnya</h2>
            <p class="text-xs text-slate-400 mt-0.5">Pengalaman kerja yang tercatat pada profil Anda.</p>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-left text-xs border-collapse">
              <thead>
                <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
                  <th class="px-5 py-3">Perusahaan</th>
                  <th class="px-5 py-3">Posisi</th>
                  <th class="px-5 py-3">Periode</th>
                  <th class="px-5 py-3">Keterangan</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <tr v-for="history in workHistories" :key="history.id">
                  <td class="px-5 py-3.5 font-medium text-slate-900">{{ history.employerName }}</td>
                  <td class="px-5 py-3.5 text-slate-600">{{ history.positionName }}</td>
                  <td class="px-5 py-3.5 text-slate-600">{{ period(history.startDate, history.endDate) }}</td>
                  <td class="px-5 py-3.5 text-slate-600">{{ orDash(history.description) }}</td>
                </tr>
                <tr v-if="workHistories.length === 0">
                  <td colspan="4" class="px-5 py-8 text-center text-slate-400">
                    Belum ada riwayat pekerjaan sebelumnya.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>

      <section
        v-else-if="activeTab === 'pendidikan'"
        role="tabpanel"
        aria-label="Riwayat Pendidikan"
        class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden"
      >
        <div class="px-5 py-4 border-b border-slate-100">
          <h2 class="text-sm font-bold text-slate-800">Riwayat Pendidikan</h2>
          <p class="text-xs text-slate-400 mt-0.5">Jenjang pendidikan formal yang tercatat.</p>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
                <th class="px-5 py-3">Jenjang</th>
                <th class="px-5 py-3">Institusi</th>
                <th class="px-5 py-3">Bidang Studi</th>
                <th class="px-5 py-3">Tahun Lulus</th>
                <th class="px-5 py-3">Pendidikan Tertinggi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="education in educations" :key="education.id">
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ education.educationLevelName }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ education.institutionName }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ orDash(education.fieldOfStudy) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ orDash(education.graduationYear) }}</td>
                <td class="px-5 py-3.5">
                  <span
                    v-if="education.isHighest"
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-semibold bg-blue-50 text-bmis-primary border border-blue-200"
                  >
                    Tertinggi
                  </span>
                  <span v-else class="text-slate-400">-</span>
                </td>
              </tr>
              <tr v-if="educations.length === 0">
                <td colspan="5" class="px-5 py-8 text-center text-slate-400">
                  Belum ada riwayat pendidikan.
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section
        v-else-if="activeTab === 'keluarga'"
        role="tabpanel"
        aria-label="Data Keluarga"
        class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden"
      >
        <div class="px-5 py-4 border-b border-slate-100">
          <h2 class="text-sm font-bold text-slate-800">Data Keluarga</h2>
          <p class="text-xs text-slate-400 mt-0.5">Anggota keluarga dan tanggungan yang tercatat.</p>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
                <th class="px-5 py-3">Nama</th>
                <th class="px-5 py-3">Hubungan</th>
                <th class="px-5 py-3">Jenis Kelamin</th>
                <th class="px-5 py-3">Tanggal Lahir</th>
                <th class="px-5 py-3">Telepon</th>
                <th class="px-5 py-3">Tanggungan</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="member in familyMembers" :key="member.id">
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ member.fullName }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ label(RELATIONSHIP_LABEL, member.relationshipType) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ label(GENDER_LABEL, member.gender) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ formatLongDate(member.birthDate) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ orDash(member.phoneNumber) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ member.isDependent ? 'Ya' : 'Tidak' }}</td>
              </tr>
              <tr v-if="familyMembers.length === 0">
                <td colspan="6" class="px-5 py-8 text-center text-slate-400">
                  Belum ada data keluarga.
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section
        v-else
        role="tabpanel"
        aria-label="Rekening Bank"
        class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden"
      >
        <div class="px-5 py-4 border-b border-slate-100">
          <h2 class="text-sm font-bold text-slate-800">Rekening Bank</h2>
          <p class="text-xs text-slate-400 mt-0.5">Rekening yang terdaftar untuk pembayaran gaji.</p>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-xs border-collapse">
            <thead>
              <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
                <th class="px-5 py-3">Bank</th>
                <th class="px-5 py-3">Nomor Rekening</th>
                <th class="px-5 py-3">Nama Pemegang</th>
                <th class="px-5 py-3">Rekening Utama</th>
                <th class="px-5 py-3">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="bank in banks" :key="bank.id">
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ bank.bankName }}</td>
                <td class="px-5 py-3.5 text-slate-600 font-mono">{{ maskLast4(bank.last4) }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ bank.holderName }}</td>
                <td class="px-5 py-3.5">
                  <span
                    v-if="bank.isPrimary"
                    class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-semibold bg-blue-50 text-bmis-primary border border-blue-200"
                  >
                    Utama
                  </span>
                  <span v-else class="text-slate-400">-</span>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ bank.isActive ? 'Aktif' : 'Nonaktif' }}</td>
              </tr>
              <tr v-if="banks.length === 0">
                <td colspan="5" class="px-5 py-8 text-center text-slate-400">
                  Belum ada rekening bank terdaftar.
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>
