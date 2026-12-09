<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, MapPin, Clock } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Komponen Gaji ──
const komponenGajiList = ref([
  { id: 1, nama: 'Gaji Pokok', kode: 'GP', aktif: true },
  { id: 2, nama: 'Tunjangan Makan', kode: 'TM', aktif: true },
  { id: 3, nama: 'Tunjangan Transport', kode: 'TT', aktif: true },
  { id: 4, nama: 'THR', kode: 'THR', aktif: true },
  { id: 5, nama: 'Bonus', kode: 'BS', aktif: false },
]);

const newKomponen = ref({
  nama: '',
  kode: '',
  aktif: true,
});

// ── STATE: Job Level/Eselon ──
const jobLevelList = ref([
  { id: 1, nama: 'Kepala Perusahaan', eselon: 'I', gapok: 0 },
  { id: 2, nama: 'Kepala Divisi', eselon: 'II', gapok: 0 },
  { id: 3, nama: 'Manager', eselon: 'III', gapok: 0 },
  { id: 4, nama: 'Supervisor', eselon: 'IV', gapok: 0 },
  { id: 5, nama: 'Staff', eselon: 'V', gapok: 0 },
]);

const newJobLevel = ref({
  nama: '',
  eselon: 'V',
  gapok: 0,
});

const saveKomponen = () => {
  showToast('Komponen gaji berhasil disimpan');
};

const saveJobLevel = () => {
  showToast('Job level berhasil disimpan');
};

const showToast = (msg: string) => {
  console.log('Toast:', msg);
};
</script>

<template>
  <div class="min-h-screen bg-gray-50 py-6">
    <div class="max-w-7xl mx-auto px-4">
      <div class="flex h-screen max-w-full overflow-hidden bg-page">
        <!-- Sidebar -->
        <AppSidebar />

        <!-- Main Content -->
        <div class="ml-64 flex min-h-0 min-w-0 flex-1 flex-col">
          <!-- Header -->
          <header class="shrink-0 border-b border-line px-6 py-5">
            <div class="flex flex-wrap items-start justify-between gap-4">
              <div>
                <h1 class="text-2xl font-bold tracking-tight text-[#171C1F]">
                  Manajemen Mapping Gaji
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Setup komponen gaji, job level, dan eselon pegawai
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="router.push('/')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Kembali ke Dashboard
                </button>
              </div>
            </div>
          </header>

          <!-- Content -->
          <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

            <!-- ── KOMPONEN GAJI ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Data Komponen Gaji</h2>

              <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 mb-6">
                <!-- Tabel daftar komponen -->
                <div>
                  <div class="rounded-2xl bg-white p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Daftar Komponen</h3>
                    <div class="overflow-x-auto">
                      <table class="w-full text-sm">
                        <thead>
                          <tr class="border-b border-line">
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nama</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Kode</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Aktif</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr v-for="(item, index) in komponenGajiList" :key="item.id">
                            <td class="py-2.5 font-medium text-slate-600">{{ index + 1 }}</td>
                            <td class="py-2.5 text-slate-700">{{ item.nama }}</td>
                            <td class="py-2.5 text-slate-600">{{ item.kode }}</td>
                            <td class="py-2.5">
                              <span
                                v-if="item.aktif"
                                class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium bg-teal-100 text-teal-800"
                              >
                                Aktif
                              </span>
                              <span
                                v-else
                                class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium bg-slate-100 text-slate-500"
                              >
                                Tidak Aktif
                              </span>
                            </td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>

                <!-- Form tambah komponen -->
                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Tambah Komponen Gaji Baru</h3>

                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">Nama Komponen</label>
                        <input
                          v-model="newKomponen.nama"
                          type="text"
                          class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">Kode</label>
                        <input
                          v-model="newKomponen.kode"
                          type="text"
                          class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                          placeholder="Contoh: GP, TM, TT"
                        />
                      </div>
                    </div>

                    <div class="mt-4">
                      <label class="block text-sm font-medium text-slate-700 mb-2">Aktif</label>
                      <div class="flex items-center gap-2">
                        <label
                          class="flex items-center gap-2 rounded bg-teal-50 px-3 py-1.5 cursor-pointer hover:bg-teal-100 transition-colors"
                        >
                          <input type="radio" v-model="newKomponen.aktif" value="true" class="rounded-w" />
                          <span>Ya</span>
                        </label>
                        <label
                          class="flex items-center gap-2 rounded bg-slate-200 px-3 py-1.5 cursor-pointer hover:bg-slate-100 transition-colors"
                        >
                          <input type="radio" v-model="newKomponen.aktif" value="false" class="rounded-w" />
                          <span>Tidak</span>
                        </label>
                      </div>
                    </div>

                    <div class="mt-6 flex justify-end gap-3">
                      <button
                        type="button"
                        @click="saveKomponen"
                        class="flex justify-center items-center rounded-lg bg-[#0084c4] px-4 py-2 text-sm font-medium text-white hover:bg-[#006fa3] transition-colors"
                      >
                        <svg
                          width="14"
                          height="14"
                          viewBox="0 0 24 24"
                          fill="none"
                          stroke="currentColor"
                          stroke-width="2"
                        >
                          <path d="M12 5v14M5 12h14" />
                        </svg>
                        Simpan Komponen
                      </button>
                      <button
                        type="button"
                        @click="newKomponen = { nama: '', kode: '', aktif: true }"
                        class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors"
                      >
                        Batal
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- ── JOB LEVEL / ESELON ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Job Level & Eselon</h2>

              <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">

                <!-- Tabel job level -->
                <div>
                  <div class="rounded-2xl bg-white p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Daftar Job Level</h3>
                    <div class="overflow-x-auto">
                      <table class="w-full text-sm">
                        <thead>
                          <tr class="border-b border-line">
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Level</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Eselon</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Gapok Dasar</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr v-for="(item, index) in jobLevelList" :key="item.id">
                            <td class="py-2.5 font-medium text-slate-600">{{ index + 1 }}</td>
                            <td class="py-2.5 text-slate-700">{{ item.nama }}</td>
                            <td class="py-2.5 text-slate-600">{{ item.eselon }}</td>
                            <td class="py-2.5 text-slate-600">Rp {{ item.gapok }}</td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>

                <!-- Form tambah job level -->
                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Tambah Job Level Baru</h3>

                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">Nama Level</label>
                        <input
                          v-model="newJobLevel.nama"
                          type="text"
                          class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                        />
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">Eselon</label>
                        <select v-model="newJobLevel.eselon" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none appearance-none">
                          <option value="I">I</option>
                          <option value="II">II</option>
                          <option value="III">III</option>
                          <option value="IV">IV</option>
                          <option value="V">V</option>
                        </select>
                      </div>
                    </div>

                    <div class="mt-4 pt-4 border-t border-slate-100">
                      <label class="block text-sm font-medium text-slate-700 mb-2">Gapok Dasar (Rp)</label>
                      <input
                        type="number"
                        v-model.number="newJobLevel.gapok"
                        :min="0"
                        class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                      />
                    </div>

                    <div class="mt-6 flex justify-end gap-3">
                      <button
                        type="button"
                        @click="saveJobLevel"
                        class="rounded-lg bg-[#0084c4] px-4 py-2 text-sm font-medium text-white hover:bg-[#006fa3] transition-colors"
                      >
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                          <path d="M12 5v14M5 12h14" />
                        </svg>
                        Simpan Level
                      </button>
                      <button
                        type="button"
                        @click="newJobLevel = { nama: '', eselon: 'V', gapok: 0 }"
                        class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors"
                      >
                        Batal
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>