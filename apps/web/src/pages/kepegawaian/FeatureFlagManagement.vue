<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { Flag, PlusCircle, RefreshCw, Search } from 'lucide-vue-next';
import FormModal from '@/components/kepegawaian/FormModal.vue';
import { useToast } from '@/composables/useToast';
import {
  featureFlagAdminCreate,
  featureFlagAdminList,
  featureFlagAdminUpdate,
  type FeatureFlag,
} from '@/services/featureFlagAdminApi';

const { showToast } = useToast();

const flags = ref<FeatureFlag[]>([]);
const loading = ref(false);
const error = ref('');
const search = ref('');
const savingKey = ref('');

const showModal = ref(false);
const modalMode = ref<'create' | 'edit'>('create');
const form = ref({ key: '', description: '', enabled: false });
const formError = ref('');

async function load() {
  loading.value = true;
  error.value = '';
  try {
    const result = await featureFlagAdminList();
    if (!result.ok) {
      error.value = result.error.message || 'Gagal memuat feature flag';
      return;
    }
    flags.value = result.data;
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Gagal memuat feature flag';
  } finally {
    loading.value = false;
  }
}

onMounted(load);

function openCreate() {
  modalMode.value = 'create';
  form.value = { key: '', description: '', enabled: false };
  formError.value = '';
  showModal.value = true;
}

function openEdit(flag: FeatureFlag) {
  modalMode.value = 'edit';
  form.value = { key: flag.key, description: flag.description, enabled: flag.enabled };
  formError.value = '';
  showModal.value = true;
}

async function toggle(flag: FeatureFlag) {
  savingKey.value = flag.key;
  try {
    const result = await featureFlagAdminUpdate(flag.key, {
      description: flag.description,
      enabled: !flag.enabled,
    });
    if (!result.ok) {
      showToast(result.error.message || 'Gagal mengubah status feature flag', 'error');
      return;
    }
    flags.value = flags.value.map((item) => (item.key === flag.key ? result.data : item));
    showToast(`Feature flag ${flag.key} ${result.data.enabled ? 'diaktifkan' : 'dinonaktifkan'}.`, 'success');
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal mengubah status feature flag', 'error');
  } finally {
    savingKey.value = '';
  }
}

async function save() {
  formError.value = '';
  const key = form.value.key.trim();
  if (!/^[a-z][a-z0-9_]{0,62}$/.test(key)) {
    formError.value = 'Key harus diawali huruf kecil dan hanya boleh berisi huruf kecil, angka, atau underscore.';
    return;
  }
  if (!form.value.description.trim()) {
    formError.value = 'Deskripsi wajib diisi.';
    return;
  }
  try {
    const result =
      modalMode.value === 'create'
        ? await featureFlagAdminCreate({
            key,
            description: form.value.description.trim(),
            enabled: form.value.enabled,
          })
        : await featureFlagAdminUpdate(key, {
            description: form.value.description.trim(),
            enabled: form.value.enabled,
          });
    if (!result.ok) {
      formError.value = result.error.message || 'Gagal menyimpan feature flag';
      return;
    }
    showModal.value = false;
    await load();
    showToast('Feature flag berhasil disimpan.', 'success');
  } catch (e: unknown) {
    formError.value = e instanceof Error ? e.message : 'Gagal menyimpan feature flag';
  }
}

function filteredFlags(): FeatureFlag[] {
  const q = search.value.trim().toLowerCase();
  if (!q) return flags.value;
  return flags.value.filter(
    (flag) => flag.key.toLowerCase().includes(q) || flag.description.toLowerCase().includes(q),
  );
}

function formatDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('id-ID');
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Feature Flag</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Feature Flag</h1>
      <p class="text-slate-500 text-xs mb-0">Aktifkan atau nonaktifkan fitur aplikasi web dan mobile secara terpusat.</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Flag :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Feature Flag</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ flags.length }} flag
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Perubahan flag berlaku langsung untuk semua pengguna.</p>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-300 bg-white text-slate-700 hover:bg-slate-50 text-xs font-semibold transition-colors cursor-pointer"
            @click="load"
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
            <span>Tambah Flag</span>
          </button>
        </div>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="relative min-w-[260px] max-w-md flex-1">
          <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            v-model="search"
            type="text"
            aria-label="Cari feature flag"
            placeholder="Cari key atau deskripsi..."
            class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
          />
        </div>
      </div>

      <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
        <span>{{ error }}</span>
        <button type="button" class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100" @click="load">
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Key</th>
              <th class="px-5 py-3">Deskripsi</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3">Diperbarui</th>
              <th class="px-5 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="5" class="px-5 py-8 text-center text-slate-400">Memuat feature flag...</td>
            </tr>
            <template v-else>
              <tr v-for="flag in filteredFlags()" :key="flag.key" class="hover:bg-slate-50/80 transition-colors">
                <td class="px-5 py-3.5 font-mono font-semibold text-slate-900">{{ flag.key }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ flag.description }}</td>
                <td class="px-5 py-3.5">
                  <button
                    type="button"
                    role="switch"
                    :aria-checked="flag.enabled"
                    :aria-label="`Toggle ${flag.key}`"
                    :disabled="savingKey === flag.key"
                    class="inline-flex items-center gap-2 px-2 py-1 rounded-full border text-[11px] font-semibold transition-colors cursor-pointer disabled:opacity-50"
                    :class="flag.enabled ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'"
                    @click="toggle(flag)"
                  >
                    <span class="w-2 h-2 rounded-full" :class="flag.enabled ? 'bg-emerald-500' : 'bg-slate-400'"></span>
                    {{ flag.enabled ? 'Aktif' : 'Nonaktif' }}
                  </button>
                </td>
                <td class="px-5 py-3.5 text-slate-500">{{ formatDate(flag.updated_at) }}</td>
                <td class="px-5 py-3.5 text-right">
                  <button
                    type="button"
                    class="px-2 py-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openEdit(flag)"
                  >
                    Edit
                  </button>
                </td>
              </tr>
              <tr v-if="filteredFlags().length === 0">
                <td colspan="5" class="px-5 py-10 text-center text-slate-500 font-medium">Belum ada feature flag.</td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>

    <FormModal
      :is-open="showModal"
      :title="modalMode === 'create' ? 'Tambah Feature Flag' : `Edit Feature Flag ${form.key}`"
      @submit="save"
      @cancel="showModal = false"
    >
      <div class="space-y-1.5">
        <label for="flag-key" class="block text-xs font-bold text-slate-700">Key <span class="text-rose-500">*</span></label>
        <input
          id="flag-key"
          v-model="form.key"
          type="text"
          required
          :disabled="modalMode === 'edit'"
          placeholder="contoh: payroll_auto_schedule"
          class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE] disabled:bg-slate-50 disabled:text-slate-500"
        />
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label for="flag-description" class="block text-xs font-bold text-slate-700">Deskripsi <span class="text-rose-500">*</span></label>
        <textarea
          id="flag-description"
          v-model="form.description"
          rows="3"
          required
          class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]"
        ></textarea>
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label class="inline-flex items-center gap-2 text-xs text-slate-600 cursor-pointer py-1">
          <input v-model="form.enabled" type="checkbox" class="rounded border-slate-300 text-[#0058BE] focus:ring-[#0058BE]" />
          <span>Aktifkan fitur ini</span>
        </label>
      </div>
      <p v-if="formError" role="alert" class="sm:col-span-2 text-xs font-medium text-rose-600">{{ formError }}</p>
    </FormModal>
  </div>
</template>
