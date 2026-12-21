<script setup lang="ts">
import { ChevronLeft, ChevronRight, Search, Menu, PlusCircle } from 'lucide-vue-next';
import { useToast } from '@/composables/useToast';
import FormModal from '@/components/kepegawaian/FormModal.vue';
import { ref, onMounted, watch } from 'vue';
import { useMenuApi } from '@/services/menuApi';

const { listMenus, createMenu, updateMenu, deleteMenu } = useMenuApi();
const { showToast } = useToast();

const MENU_PAGE_SIZE = 10;

const search = ref('');
const page = ref(1);
const menus = ref([] as any[]);
const total = ref(0);
const loading = ref(false);
const error = ref('');

const totalPages = ref(1);
const rangeStart = ref(0);
const rangeEnd = ref(0);

async function loadMenus() {
  loading.value = true;
  error.value = '';
  try {
    const result = await listMenus({
      search: search.value,
      page: page.value,
      pageSize: MENU_PAGE_SIZE,
    });
    if (!result.ok) {
      error.value = result.error?.message || 'Gagal memuat menu';
      return;
    }
    menus.value = result.data.data;
    total.value = result.data.total;
    totalPages.value = Math.max(1, Math.ceil(total.value / MENU_PAGE_SIZE));
    rangeStart.value = total.value > 0 ? (page.value - 1) * MENU_PAGE_SIZE + 1 : 0;
    rangeEnd.value = Math.min(page.value * MENU_PAGE_SIZE, total.value);
  } catch {
    error.value = 'Gagal memuat menu';
  } finally {
    loading.value = false;
  }
}

watch([search], () => {
  page.value = 1;
  void loadMenus();
});

watch(page, () => {
  void loadMenus();
});

onMounted(() => {
  void loadMenus();
});

const showModal = ref(false);
const modalTitle = ref('');
const form = ref({
  name: '',
  url: '',
  parent_id: null as number | null,
  guard_name: 'web',
  sort_order: 0,
  icon: null as string | null,
});
const menuId = ref(0);

async function openCreateModal() {
  modalTitle.value = 'Tambah Menu';
  showModal.value = true;
  form.value = { name: '', url: '', parent_id: null, guard_name: 'web', sort_order: 0, icon: null };
  menuId.value = 0;
}

async function openEditModal(menu: any) {
  modalTitle.value = 'Edit Menu';
  showModal.value = true;
  form.value = {
    name: menu.name,
    url: menu.url,
    parent_id: menu.parent_id,
    guard_name: menu.guard_name,
    sort_order: menu.sort_order,
    icon: menu.icon,
  };
  menuId.value = menu.id;
}

async function saveMenu() {
  const payload = {
    name: form.value.name,
    url: form.value.url,
    parent_id: form.value.parent_id ? Number(form.value.parent_id) : null,
    guard_name: 'web',
    sort_order: Number(form.value.sort_order) || 0,
    icon: form.value.icon || null,
  };
  if (menuId.value === 0) {
    const result = await createMenu(payload);
    if (result.ok) {
      await loadMenus();
      showModal.value = false;
      closeModal();
      showToast('Menu berhasil dibuat', 'success');
    } else {
      showToast(result.error?.message || 'Gagal membuat menu', 'error');
    }
  } else {
    const result = await updateMenu(String(menuId.value), payload);
    if (result.ok) {
      await loadMenus();
      showModal.value = false;
      closeModal();
      showToast('Menu berhasil diupdate', 'success');
    } else {
      showToast(result.error?.message || 'Gagal mengupdate menu', 'error');
    }
  }
}

function closeModal() {
  showModal.value = false;
  modalTitle.value = '';
  form.value = { name: '', url: '', parent_id: null, guard_name: 'web', sort_order: 0, icon: null };
  menuId.value = 0;
}

function deleteMenuConfirm(id: number) {
  if (confirm('Yakin menghapus menu ini?')) {
    void deleteMenu(String(id)).then((result) => {
      if (result.ok) {
        loadMenus();
        showToast('Menu berhasil dihapus', 'success');
      } else {
        showToast(result.error?.message || 'Gagal menghapus menu', 'error');
      }
    });
  }
}

watch(menuId, () => {
  if (menuId.value === 0) {
    form.value = { name: '', url: '', parent_id: null, guard_name: 'web', sort_order: 0, icon: null };
  }
});
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Pengelolaan Menu</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Pengelolaan Menu</h1>
      <p class="text-slate-500 text-xs mb-0">Kelola menu navigasi sistem.</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Menu :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Menu</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ total }} menu
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Daftar lengkap menu navigasi dengan parent/child structure.</p>
          </div>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
          @click="openCreateModal"
        >
          <PlusCircle :size="14" />
          <span>Tambah Menu</span>
        </button>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <div class="relative min-w-[260px] max-w-md flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="search"
              type="text"
              aria-label="Cari menu"
              placeholder="Cari nama menu atau URL..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>
        </div>
      </div>

      <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
        <span>Data menu gagal dimuat.</span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
          @click="loadMenus"
        >
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Nama Menu</th>
              <th class="px-5 py-3">URL</th>
              <th class="px-5 py-3">Parent</th>
              <th class="px-5 py-3">Guard</th>
              <th class="px-5 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="5" class="px-5 py-8 text-center text-slate-400">
                Memuat data menu...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="menu in menus"
                :key="menu.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ menu.name }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ menu.url }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ menu.parent_id || '-' }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ menu.guard_name }}</td>
                <td class="px-5 py-3.5">
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openEditModal(menu)"
                  >
                    Edit
                  </button>
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-red-600 border border-red-200 hover:bg-red-200 transition-colors cursor-pointer"
                    @click="deleteMenuConfirm(menu.id)"
                  >
                    Hapus
                  </button>
                </td>
              </tr>

              <tr v-if="menus.length === 0">
                <td colspan="5" class="px-5 py-10 text-center">
                  <p class="text-slate-500 font-medium">Tidak ada menu yang cocok dengan filter.</p>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>

      <div
        v-if="!error"
        class="px-5 py-3.5 border-t border-slate-100 bg-white flex flex-wrap items-center justify-between gap-3 text-xs text-slate-500"
      >
        <span v-if="total === 0">Menampilkan 0 dari 0 menu</span>
        <span v-else>Menampilkan {{ rangeStart }}-{{ rangeEnd }} dari {{ total }} menu</span>
        <div class="flex items-center gap-3">
          <span>Halaman {{ page }} dari {{ totalPages }}</span>
          <div class="flex items-center gap-1">
            <button
              type="button"
              :disabled="page === 1"
              class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
              @click="page--"
            >
              <ChevronLeft :size="13" />
              <span>Sebelumnya</span>
            </button>
            <button
              type="button"
              :disabled="page >= totalPages"
              class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
              @click="page++"
            >
              <span>Selanjutnya</span>
              <ChevronRight :size="13" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <FormModal :is-open="showModal" :title="modalTitle" @submit="saveMenu" @cancel="closeModal">
      <div class="space-y-1.5">
        <label for="menu-name" class="block text-xs font-bold text-slate-700">Nama Menu <span class="text-rose-500">*</span></label>
        <input id="menu-name" v-model="form.name" type="text" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="menu-url" class="block text-xs font-bold text-slate-700">URL <span class="text-rose-500">*</span></label>
        <input id="menu-url" v-model="form.url" type="text" required placeholder="/payroll/dashboard" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="menu-order" class="block text-xs font-bold text-slate-700">Urutan <span class="text-rose-500">*</span></label>
        <input id="menu-order" v-model.number="form.sort_order" type="number" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="menu-parent" class="block text-xs font-bold text-slate-700">ID Parent</label>
        <input id="menu-parent" v-model="form.parent_id" type="number" placeholder="Kosongkan untuk menu utama" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label for="menu-icon" class="block text-xs font-bold text-slate-700">Icon</label>
        <input id="menu-icon" v-model="form.icon" type="text" placeholder="Nama icon (opsional)" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
    </FormModal>
  </div>
</template>