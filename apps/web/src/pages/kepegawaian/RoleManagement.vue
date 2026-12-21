<script setup lang="ts">
import { ChevronLeft, ChevronRight, Search, Shield, PlusCircle } from 'lucide-vue-next';
import { useToast } from '@/composables/useToast';
import FormModal from '@/components/kepegawaian/FormModal.vue';
import { ref, watch, onMounted } from 'vue';
import { useRoleApi } from '@/services/roleApi';
import { permissionApiList } from '@/services/permissionApi';
import {
  assignRolePermission,
  listRolePermissions,
  removeRolePermission,
} from '@/services/accessApi';
import type { PermissionListItem, RoleListItem } from '@/types/employee';

const { listRoles, createRole, updateRole, deleteRole } = useRoleApi();
const { showToast } = useToast();

const ROLE_PAGE_SIZE = 10;

const search = ref('');
const page = ref(1);
const roles = ref([] as any[]);
const total = ref(0);
const loading = ref(false);
const error = ref('');

const totalPages = ref(1);
const rangeStart = ref(0);
const rangeEnd = ref(0);

async function loadRoles() {
  loading.value = true;
  error.value = '';
  try {
    const result = await listRoles({
      search: search.value,
      page: page.value,
      pageSize: ROLE_PAGE_SIZE,
    });
    if (!result.ok) {
      error.value = result.error?.message || 'Gagal memuat role';
      return;
    }
    roles.value = result.data.data;
    total.value = result.data.total;
    totalPages.value = Math.max(1, Math.ceil(total.value / ROLE_PAGE_SIZE));
    rangeStart.value = total.value > 0 ? (page.value - 1) * ROLE_PAGE_SIZE + 1 : 0;
    rangeEnd.value = Math.min(page.value * ROLE_PAGE_SIZE, total.value);
  } catch {
    error.value = 'Gagal memuat role';
  } finally {
    loading.value = false;
  }
}

watch(search, () => {
  page.value = 1;
  void loadRoles();
});

watch(page, () => {
  void loadRoles();
});

onMounted(() => {
  void loadRoles();
});

const showModal = ref(false);
const modalTitle = ref('');
const form = ref({
  name: '',
  guard_name: 'web',
});
const roleId = ref(0);

async function openCreateModal() {
  modalTitle.value = 'Tambah Role';
  showModal.value = true;
  form.value = { name: '', guard_name: 'web' };
  roleId.value = 0;
}

async function openEditModal(role: any) {
  modalTitle.value = 'Edit Role';
  showModal.value = true;
  form.value = {
    name: role.name,
    guard_name: role.guard_name,
  };
  roleId.value = role.id;
}

async function saveRole() {
  if (roleId.value === 0) {
    const result = await createRole({
      name: form.value.name,
      guard_name: form.value.guard_name,
    });
    if (result.ok) {
      await loadRoles();
      showModal.value = false;
      closeModal();
      showToast('Role berhasil dibuat', 'success');
    } else {
      showToast(result.error?.message || 'Gagal membuat role', 'error');
    }
  } else {
    const result = await updateRole(String(roleId.value), {
      name: form.value.name,
      guard_name: form.value.guard_name,
    });
    if (result.ok) {
      await loadRoles();
      showModal.value = false;
      closeModal();
      showToast('Role berhasil diupdate', 'success');
    } else {
      showToast(result.error?.message || 'Gagal mengupdate role', 'error');
    }
  }
}

function closeModal() {
  showModal.value = false;
  modalTitle.value = '';
  form.value = { name: '', guard_name: 'web' };
  roleId.value = 0;
}

function deleteRoleConfirm(id: number) {
  if (confirm('Yakin menghapus role ini?')) {
    void deleteRole(String(id)).then((result) => {
      if (result.ok) {
        loadRoles();
        showToast('Role berhasil dihapus', 'success');
      } else {
        showToast(result.error?.message || 'Gagal menghapus role', 'error');
      }
    });
  }
}

watch(roleId, () => {
  if (roleId.value === 0) {
    form.value = { name: '', guard_name: 'web' };
  }
});

const permissionModalOpen = ref(false);
const permissionModalRole = ref<RoleListItem | null>(null);
const permissionOptions = ref<PermissionListItem[]>([]);
const selectedPermissionIds = ref<number[]>([]);
const initialPermissionIds = ref<number[]>([]);
const permissionModalLoading = ref(false);
const permissionModalError = ref('');
const savingPermissions = ref(false);

async function openPermissionModal(role: RoleListItem) {
  permissionModalRole.value = role;
  permissionModalOpen.value = true;
  permissionModalLoading.value = true;
  permissionModalError.value = '';
  permissionOptions.value = [];
  selectedPermissionIds.value = [];
  initialPermissionIds.value = [];

  const [permissionsResult, assignedResult] = await Promise.all([
    permissionApiList({ search: '', page: 1, pageSize: 1000 }),
    listRolePermissions(role.id),
  ]);
  if (!permissionsResult.ok) {
    permissionModalError.value = permissionsResult.error.message || 'Gagal memuat daftar permission';
  } else {
    permissionOptions.value = permissionsResult.data.data;
  }
  if (!assignedResult.ok) {
    permissionModalError.value ||= assignedResult.error.message || 'Gagal memuat permission role';
  } else {
    const ids = assignedResult.data.map((item) => item.permission_id);
    initialPermissionIds.value = [...ids];
    selectedPermissionIds.value = [...ids];
  }
  permissionModalLoading.value = false;
}

function closePermissionModal() {
  permissionModalOpen.value = false;
  permissionModalRole.value = null;
  permissionOptions.value = [];
  selectedPermissionIds.value = [];
  initialPermissionIds.value = [];
  permissionModalError.value = '';
}

async function saveRolePermissions() {
  if (!permissionModalRole.value || savingPermissions.value) return;
  savingPermissions.value = true;
  const roleId = permissionModalRole.value.id;
  const selected = new Set(selectedPermissionIds.value);
  const initial = new Set(initialPermissionIds.value);
  let failure = '';

  for (const permissionId of selected) {
    if (initial.has(permissionId)) continue;
    const result = await assignRolePermission(roleId, permissionId);
    if (!result.ok) {
      failure = result.error.message || 'Gagal menambahkan permission';
      break;
    }
  }
  if (!failure) {
    for (const permissionId of initial) {
      if (selected.has(permissionId)) continue;
      const result = await removeRolePermission(roleId, permissionId);
      if (!result.ok) {
        failure = result.error.message || 'Gagal menghapus permission';
        break;
      }
    }
  }

  if (failure) {
    const refreshed = await listRolePermissions(roleId);
    if (refreshed.ok) {
      const ids = refreshed.data.map((item) => item.permission_id);
      initialPermissionIds.value = [...ids];
      selectedPermissionIds.value = [...ids];
    }
    permissionModalError.value = failure;
    showToast(failure, 'error');
  } else {
    showToast('Permission role berhasil disimpan', 'success');
    closePermissionModal();
  }
  savingPermissions.value = false;
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Pengelolaan Role</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Pengelolaan Role</h1>
      <p class="text-slate-500 text-xs mb-0">Kelola role akses sistem.</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Shield :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Role</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ total }} role
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Daftar lengkap role akses dengan guard name.</p>
          </div>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
          @click="openCreateModal"
        >
          <PlusCircle :size="14" />
          <span>Tambah Role</span>
        </button>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <div class="relative min-w-[260px] max-w-md flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="search"
              type="text"
              aria-label="Cari role"
              placeholder="Cari nama role atau guard name..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>
        </div>
      </div>

      <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
        <span>Data role gagal dimuat.</span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
          @click="loadRoles"
        >
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Nama Role</th>
              <th class="px-5 py-3">Guard Name</th>
              <th class="px-5 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="3" class="px-5 py-8 text-center text-slate-400">
                Memuat data role...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="role in roles"
                :key="role.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ role.name }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ role.guard_name }}</td>
                <td class="px-5 py-3.5">
                  <button
                    class="px-2 py-1 mr-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openPermissionModal(role)"
                  >
                    Atur Permission
                  </button>
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openEditModal(role)"
                  >
                    Edit
                  </button>
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-red-600 border border-red-200 hover:bg-red-200 transition-colors cursor-pointer"
                    @click="deleteRoleConfirm(role.id)"
                  >
                    Hapus
                  </button>
                </td>
              </tr>

              <tr v-if="roles.length === 0">
                <td colspan="3" class="px-5 py-10 text-center">
                  <p class="text-slate-500 font-medium">Tidak ada role yang cocok dengan filter.</p>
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
        <span v-if="total === 0">Menampilkan 0 dari 0 role</span>
        <span v-else>Menampilkan {{ rangeStart }}-{{ rangeEnd }} dari {{ total }} role</span>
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

    <FormModal :is-open="showModal" :title="modalTitle" @submit="saveRole" @cancel="closeModal">
      <div class="space-y-1.5">
        <label for="role-name" class="block text-xs font-bold text-slate-700">Nama Role <span class="text-rose-500">*</span></label>
        <input id="role-name" v-model="form.name" type="text" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="role-guard" class="block text-xs font-bold text-slate-700">Guard Name <span class="text-rose-500">*</span></label>
        <input id="role-guard" v-model="form.guard_name" type="text" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
    </FormModal>

    <FormModal
      :is-open="permissionModalOpen"
      :title="`Atur Permission - ${permissionModalRole?.name ?? ''}`"
      submit-text="Simpan Permission"
      :is-submitting="savingPermissions"
      @submit="saveRolePermissions"
      @cancel="closePermissionModal"
    >
      <div class="sm:col-span-2 space-y-2">
        <p class="text-xs text-slate-500">Centang permission yang dimiliki role.</p>
        <div v-if="permissionModalLoading" class="px-3 py-6 text-center text-xs text-slate-400">Memuat permission...</div>
        <div v-else-if="permissionModalError" role="alert" class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700">
          {{ permissionModalError }}
        </div>
        <div v-else-if="permissionOptions.length === 0" class="px-3 py-6 text-center text-xs text-slate-400">Belum ada permission tersedia.</div>
        <div v-else class="grid gap-2 sm:grid-cols-2 max-h-64 overflow-y-auto">
          <label
            v-for="permission in permissionOptions"
            :key="permission.id"
            class="flex items-center gap-2 rounded-lg border border-slate-200 px-3 py-2 text-xs text-slate-700 cursor-pointer hover:bg-slate-50"
          >
            <input v-model="selectedPermissionIds" type="checkbox" :value="permission.id" class="rounded border-slate-300" />
            <span class="font-semibold">{{ permission.name }}</span>
            <span class="text-slate-400">({{ permission.guard_name }})</span>
          </label>
        </div>
      </div>
    </FormModal>
  </div>
</template>