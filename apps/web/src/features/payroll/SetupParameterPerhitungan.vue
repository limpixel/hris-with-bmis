<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { Save } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: BPJS Kesehatan Rate ──
const bpjsKesehatanRate = ref(5500000);
const berlakuMulaiKesehatan = ref(new Date());
const berlakuSampaiKesehatan = ref(new Date(2025, 11, 31));
const persenPerusahaanKesehatan = ref(0.05);
const persenKaryawanKesehatan = ref(0.03);
const batasUpahMaxKesehatan = ref(15000000);
const keteranganKesehatan = ref('Menurut Permen Kesehatan No. 53/2016');

// ── STATE: BPJS Ketenaga Kerjaan ──
const jenisProgramTK = ref('JHT');
const persenKaryawanTK = ref(0.02);
const persenPerusahaanTK = ref(0.03);
const batasUpahMaxTK = ref(13000000);

// ── STATE: PTKP ──
const ptkpKategori = ref('A');
const ptkpKode = ref('TK/0');
const ptkpNilai = ref(54000000);

// ── STATE: Tarif Progresif PASAL 17 ──
const tarifLapisan = ref(1);
const batasBawah = ref(0);
const batasAtas = ref(50000000);
const tarifPersen = ref(0.05);

// ── STATE: Validasi ──
const isSaving = ref(false);

// ── SAVED DATA ──
const savedData = ref({
  bpjsKesehatan: null as {
    berlakuMulai: string;
    berlakuSampai: string;
    persenPerusahaan: number;
    persenKaryawan: number;
    batasUpahMax: number;
    keterangan: string;
  } | null,
  bpjsTK: null as {
    jenisProgram: string;
    persenKaryawan: number;
    persenPerusahaan: number;
    batasUpahMax: number;
  } | null,
  ptkp: null as { kategori: string; kode: string; nilai: number } | null,
  tarifProgresif: null as {
    lapisan: number;
    batasBawah: number;
    batasAtas: number;
    persen: number;
  } | null,
});

// ── SHOW TOAST ──
const isToast = ref(false);
const toastMessage = ref('');

const showToast = (msg: string) => {
  toastMessage.value = msg;
  isToast.value = true;
  setTimeout(() => {
    isToast.value = false;
  }, 3000);
};

// ── INIT: Load Default Government Regulation Values ──
const loadDefaults = () => {
  bpjsKesehatanRate.value = 5500000;
  berlakuMulaiKesehatan.value = new Date();
  berlakuSampaiKesehatan.value = new Date(2025, 11, 31);
  persenPerusahaanKesehatan.value = 0.05;
  persenKaryawanKesehatan.value = 0.03;
  batasUpahMaxKesehatan.value = 15000000;
  keteranganKesehatan.value = 'Menurut Permen Kesehatan No. 53/2016';

  jenisProgramTK.value = 'JHT';
  persenKaryawanTK.value = 0.02;
  persenPerusahaanTK.value = 0.03;
  batasUpahMaxTK.value = 13000000;

  ptkpKategori.value = 'A';
  ptkpKode.value = 'TK/0';
  ptkpNilai.value = 54000000;

  tarifLapisan.value = 1;
  batasBawah.value = 0;
  batasAtas.value = 50000000;
  tarifPersen.value = 0.05;

  savedData.value = {
    bpjsKesehatan: null,
    bpjsTK: null,
    ptkp: null,
    tarifProgresif: null,
  };
};

// ── SAVE PARAMETERS ──
const saveParameters = () => {
  isSaving.value = true;

  const errors: string[] = [];

  if (persenPerusahaanKesehatan.value <= 0 || persenPerusahaanKesehatan.value > 1) {
    errors.push('Persentase perusahaan BPJS kesehatan harus antara 0-100%');
  }
  if (persenKaryawanKesehatan.value <= 0 || persenKaryawanKesehatan.value > 1) {
    errors.push('Persentase karyawan BPJS kesehatan harus antara 0-100%');
  }
  if (batasUpahMaxKesehatan.value <= 0) {
    errors.push('Batas upah maksimal BPJS kesehatan wajib diisi');
  }

  if (persenKaryawanTK.value <= 0 || persenKaryawanTK.value > 1) {
    errors.push('Persentase karyawan BPJS TK harus antara 0-100%');
  }
  if (persenPerusahaanTK.value <= 0 || persenPerusahaanTK.value > 1) {
    errors.push('Persentase perusahaan BPJS TK harus antara 0-100%');
  }
  if (batasUpahMaxTK.value <= 0) {
    errors.push('Batas upah maksimal BPJS TK wajib diisi');
  }

  if (ptkpNilai.value <= 0) {
    errors.push('Nilai PTKP wajib diisi dan lebih dari 0');
  }

  if (tarifPersen.value <= 0 || tarifPersen.value > 1) {
    errors.push('Persentase tarif progresif harus antara 0-100%');
  }
  if (batasBawah.value >= batasAtas.value) {
    errors.push('Batas bawah harus lebih kecil dari batas atas');
  }

  if (errors.length > 0) {
    showToast('Validasi gagal: ' + errors.join(', '));
    isSaving.value = false;
    return;
  }

  savedData.value = {
    bpjsKesehatan: {
      berlakuMulai: berlakuMulaiKesehatan.value.toISOString(),
      berlakuSampai: berlakuSampaiKesehatan.value.toISOString(),
      persenPerusahaan: persenPerusahaanKesehatan.value,
      persenKaryawan: persenKaryawanKesehatan.value,
      batasUpahMax: batasUpahMaxKesehatan.value,
      keterangan: keteranganKesehatan.value,
    },
    bpjsTK: {
      jenisProgram: jenisProgramTK.value,
      persenKaryawan: persenKaryawanTK.value,
      persenPerusahaan: persenPerusahaanTK.value,
      batasUpahMax: batasUpahMaxTK.value,
    },
    ptkp: {
      kategori: ptkpKategori.value,
      kode: ptkpKode.value,
      nilai: ptkpNilai.value,
    },
    tarifProgresif: {
      lapisan: tarifLapisan.value,
      batasBawah: batasBawah.value,
      batasAtas: batasAtas.value,
      persen: tarifPersen.value,
    },
  };

  isSaving.value = false;
  showToast('Parameter perhitungan berhasil disimpan sesuai peraturan pemerintah');
  router.push('/parameter-perhitungan');
};

// ── CANCEL ──
const cancel = () => {
  loadDefaults();
  showToast('Dibatalkan');
  router.push('/parameter-perhitungan');
};
</script>

<template>
  <div class="flex h-screen max-w-full overflow-hidden bg-page">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content -->
    <div class="ml-64 flex min-h-0 min-w-0 flex-1 flex-col">
      <!-- Top AppBar (tetap, tidak ikut scroll) -->
      <header class="shrink-0 border-b border-line px-6 py-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div>
            <h1 class="text-2xl font-bold tracking-tight text-[#171C1F]">
              Setup Parameter Perhitungan
            </h1>
            <p class="mt-1 text-xs text-slate-500">
              Parameter pengganti PP 35/2021 dan UU PPh untuk perhitungan gaji &
              pajak pegawai
            </p>
          </div>
          <div class="flex items-center gap-3">
            <button
              @click="cancel"
              type="button"
              class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors"
            >
              Batal
            </button>
            <button
              @click="saveParameters"
              :disabled="isSaving"
              class="rounded-lg bg-[#0084c4] px-4 py-2 text-sm font-medium text-white hover:bg-[#006fa3] transition-colors flex items-center gap-2"
            >
              <Save class="inline-block mr-2 text-white" /> <span v-if="!isSaving">Simpan Parameter</span><span v-else class="text-white/80">Menyimpan...</span>
            </button>
          </div>
        </div>
      </header>

      <!-- Area konten yang bisa discroll -->
      <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

        <!-- Column 1: BPJS Kesehatan -->
        <div>
          <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
            <h2 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">
              Parameter BPJS Kesehatan
            </h2>

            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Berlaku Mulai <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="date" v-model="berlakuMulaiKesehatan" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Berlaku Sampai <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="date" v-model="berlakuSampaiKesehatan" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Persentase Perusahaan <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="persenPerusahaanKesehatan" :min="0" :max="1" step="0.01" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Contoh: 0.05 = 5%</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Persentase Karyawan <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="persenKaryawanKesehatan" :min="0" :max="1" step="0.01" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Contoh: 0.03 = 3%</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Batas Atas Upah <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="batasUpahMaxKesehatan" :min="1" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Nilai maximal upah yang menjadi basis iuran</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">Keterangan</label>
                <textarea v-model="keteranganKesehatan" rows="2" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none resize-none transition-colors" />
              </div>
            </div>
          </div>

          <div class="rounded-2xl bg-teal-50 p-4 mt-4">
            <p class="text-xs text-slate-500">
              <strong>Catatan:</strong> Parameter di atas sesuai Peraturan Pemerintah dan Peraturan Mentern Kesehatan terkini. Pastikan nilai sudah sesuai dengan update terbitan pemerintah terbaru.
            </p>
          </div>
        </div>

        <!-- Column 2: BPJS Ketenaga Kerjaan -->
        <div>
          <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
            <h2 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">
              Parameter BPJS Ketenaga Kerjaan
            </h2>

            <div class="grid grid-cols-2 gap-4 space-y-4">
              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Jenis Program <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <select v-model="jenisProgramTK" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none appearance-none">
                  <option value="JHT">JHT (Jaminan Huangtinggal Tewa)</option>
                  <option value="JKK">JKK (Jaminan Kesehatan Ketenagakerjaan)</option>
                  <option value="JKM">JKM (Jaminan Kecelakaan Kerja)</option>
                  <option value="JP">JP (Jaminan Pensiun)</option>
                </select>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Persentase Karyawan <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="persenKaryawanTK" :min="0" :max="1" step="0.01" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Contoh: 0.02 = 2%</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Persentase Perusahaan <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="persenPerusahaanTK" :min="0" :max="1" step="0.01" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Contoh: 0.03 = 3%</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Batas Atas Upah <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="batasUpahMaxTK" :min="1" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Nilai maximal upah yang menjadi basis iuran</p>
              </div>
            </div>
          </div>

          <div class="rounded-2xl bg-teal-50 p-4 mt-4">
            <p class="text-xs text-slate-500">
              <strong>Catatan:</strong> Parameter sesuai peraturan Menteri Ketenaker terkini untuk iuran jaminan sosial ketenagakerjaan.
            </p>
          </div>
        </div>

        <!-- Column 3: PTKP & Tarif Progresif -->
        <div>
          <!-- PTKP Card -->
          <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
            <h2 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">
              Parameter PTKP (Pajak Pendapatan Terakhir)
            </h2>

            <div class="grid grid-cols-2 gap-4 space-y-4">
              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Golongan PTKP <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <select v-model="ptkpKategori" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none appearance-none">
                  <option value="A">Golongan A</option>
                  <option value="B">Golongan B</option>
                  <option value="C">Golongan C</option>
                </select>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Kode PTKP <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="text" v-model="ptkpKode" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" placeholder="Contoh: TK/0, K/1, K/2, K/3" />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Nilai PTKP Setahun <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="ptkpNilai" :min="1" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-600">Nilai PTKP setahun dalam rupiah (2024: Rp54.000.000 untuk golongan A)</p>
              </div>
            </div>
          </div>

          <!-- Tarif Progresif Card -->
          <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs mt-4">
            <h2 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">
              Tarif Progresif Pasal 17 UU PPh
            </h2>

            <div class="grid grid-cols-2 gap-4 space-y-4">
              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Lapisan <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="tarifLapisan" :min="1" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-500">Contoh: 1, 2, 3, dst</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Batas Bawah (Rp) <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="batasBawah" :min="0" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-500">Batas penghasilan bruto bulanan bawah</p>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-700 mb-2">
                  Batas Atas (Rp) <span class="text-xs text-slate-500 font-normal">*</span>
                </label>
                <input type="number" v-model.number="batasAtas" :min="1" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
                <p class="mt-1 text-xs text-teal-500">Batas penghasilan bruto bulanan atas</p>
              </div>
            </div>

            <div class="mt-4 pt-4 border-t border-slate-100">
              <label class="block text-sm font-medium text-slate-700 mb-2">
                Persentase Tarif <span class="text-xs text-slate-500 font-normal">*</span>
              </label>
              <input type="number" v-model.number="tarifPersen" :min="0" :max="1" step="0.01" class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors" />
              <p class="mt-1 text-xs text-teal-600">Contoh: 0.05 = 5%, 0.15 = 15%, dst</p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ── TOAST NOTIFICATION ── -->
    <Transition name="fade">
      <div
        v-if="isToast"
        class="fixed bottom-6 right-6 z-50 max-w-sm rounded-lg bg-slate-800 px-4 py-3 text-sm text-white shadow-lg"
      >
        {{ toastMessage }}
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>