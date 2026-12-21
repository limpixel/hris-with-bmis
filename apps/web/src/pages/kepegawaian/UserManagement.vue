<script setup lang="ts">
import { ChevronLeft, ChevronRight, Search, Users, PlusCircle } from 'lucide-vue-next';
import { useToast } from '@/composables/useToast';
import { useUserStore } from '@/stores/user';
import { useUserApi } from '@/services/userApi';
import { roleApiList } from '@/services/roleApi';
import {
  assignUserRole,
  listUserRoles,
  removeUserRole,
} from '@/services/accessApi';
import FormModal from '@/components/kepegawaian/FormModal.vue';
import { ref, watch, onMounted } from 'vue';
import type { RoleListItem, UserListItem } from '@/types/employee';

const { listUsers, createUser, updateUser, deleteUser } = useUserApi();
const { loadStatuses, statuses: refStatuses } = useUserStore();
const { showToast } = useToast();

const USER_PAGE_SIZE = 10;

const search = ref('');
const statusFilter = ref('');
const page = ref(1);
const users = ref<UserListItem[]>([]);
const total = ref(0);
const loading = ref(false);
const error = ref('');

const totalPages = ref(1);
const rangeStart = ref(0);
const rangeEnd = ref(0);

async function loadUsers() {
  loading.value = true;
  error.value = '';
  try {
    const result = await listUsers({
      search: search.value,
      status: statusFilter.value,
      page: page.value,
      pageSize: USER_PAGE_SIZE,
    });
    if (!result.ok) {
      error.value = result.error?.message || 'Gagal memuat user';
      return;
    }
    users.value = result.data.data;
    total.value = result.data.total;
    totalPages.value = Math.max(1, Math.ceil(total.value / USER_PAGE_SIZE));
    rangeStart.value = total.value > 0 ? (page.value - 1) * USER_PAGE_SIZE + 1 : 0;
    rangeEnd.value = Math.min(page.value * USER_PAGE_SIZE, total.value);
  } catch {
    error.value = 'Gagal memuat user';
  } finally {
    loading.value = false;
  }
}

watch([search, statusFilter], () => {
  page.value = 1;
  void loadUsers();
});

watch(page, () => {
  void loadUsers();
});

onMounted(async () => {
  await loadStatuses();
  void loadUsers();
});

// Modal untuk edit/create user
const showModal = ref(false);
const modalTitle = ref('');
const userForm = ref({
  username: '',
  email: '',
  status: 1,
  id_identitas: '',
  passwd: '',
});
const userId = ref(0);

async function openCreateModal() {
  await loadStatuses();
  modalTitle.value = 'Tambah User';
  showModal.value = true;
  userForm.value = { username: '', email: '', status: 1, id_identitas: '', passwd: '' };
  userId.value = 0;
}

async function openEditModal(user: UserListItem) {
  await loadStatuses();
  modalTitle.value = 'Edit User';
  showModal.value = true;
  userForm.value = {
    username: user.username,
    email: user.email || '',
    status: user.status,
    id_identitas: user.id_identitas || '',
    passwd: '',
  };
  userId.value = user.id_user;
}

async function saveUser() {
  if (!userForm.value.username.trim()) {
    showToast('Username wajib diisi', 'error');
    return;
  }
  if (userId.value === 0 && !userForm.value.passwd) {
    showToast('Password wajib diisi untuk user baru', 'error');
    return;
  }
  const payload = {
    username: userForm.value.username,
    email: userForm.value.email || null,
    status: userForm.value.status,
    id_identitas: userForm.value.id_identitas,
    passwd: userForm.value.passwd || undefined,
  };
  if (userId.value === 0) {
    const result = await createUser(payload as Omit<import('@/types/employee').User, 'id_user'>);
    if (result.ok) {
      await loadUsers();
      showModal.value = false;
      closeModal();
      showToast('User berhasil dibuat', 'success');
    } else {
      showToast(result.error?.message || 'Gagal membuat user', 'error');
    }
  } else {
    const result = await updateUser(String(userId.value), payload as Omit<import('@/types/employee').User, 'id_user'>);
    if (result.ok) {
      await loadUsers();
      showModal.value = false;
      closeModal();
      showToast('User berhasil diupdate', 'success');
    } else {
      showToast(result.error?.message || 'Gagal mengupdate user', 'error');
    }
  }
}

function closeModal() {
  showModal.value = false;
  modalTitle.value = '';
  userForm.value = { username: '', email: '', status: 1, id_identitas: '', passwd: '' };
  userId.value = 0;
}

function deleteUserConfirm(id: number) {
  if (confirm('Yakin menghapus user ini?')) {
    void deleteUser(String(id)).then((result) => {
      if (result.ok) {
        loadUsers();
        showToast('User berhasil dihapus', 'success');
      } else {
        showToast(result.error?.message || 'Gagal menghapus user', 'error');
      }
    });
  }
}

watch(userId, () => {
  if (userId.value === 0) {
    userForm.value = { username: '', email: '', status: 1, id_identitas: '', passwd: '' };
  }
});

const roleModalOpen = ref(false);
const roleModalUser = ref<UserListItem | null>(null);
const roleOptions = ref<RoleListItem[]>([]);
const selectedRoleIds = ref<number[]>([]);
const initialRoleIds = ref<number[]>([]);
const roleModalLoading = ref(false);
const roleModalError = ref('');
const savingRoles = ref(false);

async function openRoleModal(user: UserListItem) {
  roleModalUser.value = user;
  roleModalOpen.value = true;
  roleModalLoading.value = true;
  roleModalError.value = '';
  roleOptions.value = [];
  selectedRoleIds.value = [];
  initialRoleIds.value = [];

  const [rolesResult, assignedResult] = await Promise.all([
    roleApiList({ search: '', page: 1, pageSize: 1000 }),
    listUserRoles(user.id_user),
  ]);
  if (!rolesResult.ok) {
    roleModalError.value = rolesResult.error.message || 'Gagal memuat daftar role';
  } else {
    roleOptions.value = rolesResult.data.data;
  }
  if (!assignedResult.ok) {
    roleModalError.value ||= assignedResult.error.message || 'Gagal memuat role user';
  } else {
    const ids = assignedResult.data.map((item) => item.role_id);
    initialRoleIds.value = [...ids];
    selectedRoleIds.value = [...ids];
  }
  roleModalLoading.value = false;
}

function closeRoleModal() {
  roleModalOpen.value = false;
  roleModalUser.value = null;
  roleOptions.value = [];
  selectedRoleIds.value = [];
  initialRoleIds.value = [];
  roleModalError.value = '';
}

async function saveUserRoles() {
  if (!roleModalUser.value || savingRoles.value) return;
  savingRoles.value = true;
  const userId = roleModalUser.value.id_user;
  const selected = new Set(selectedRoleIds.value);
  const initial = new Set(initialRoleIds.value);
  let failure = '';

  for (const roleId of selected) {
    if (initial.has(roleId)) continue;
    const result = await assignUserRole(userId, roleId);
    if (!result.ok) {
      failure = result.error.message || 'Gagal menambahkan role';
      break;
    }
  }
  if (!failure) {
    for (const roleId of initial) {
      if (selected.has(roleId)) continue;
      const result = await removeUserRole(userId, roleId);
      if (!result.ok) {
        failure = result.error.message || 'Gagal menghapus role';
        break;
      }
    }
  }

  if (failure) {
    const refreshed = await listUserRoles(userId);
    if (refreshed.ok) {
      const ids = refreshed.data.map((item) => item.role_id);
      initialRoleIds.value = [...ids];
      selectedRoleIds.value = [...ids];
    }
    roleModalError.value = failure;
    showToast(failure, 'error');
  } else {
    showToast('Role user berhasil disimpan', 'success');
    closeRoleModal();
  }
  savingRoles.value = false;
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Pengelolaan User</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Pengelolaan User</h1>
      <p class="text-slate-500 text-xs mb-0">Kelola akun pengguna sistem dengan role dan permission.</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Users :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar User</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ total }} user
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Daftar lengkap akun pengguna dengan status dan email.</p>
          </div>
        </div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
          @click="openCreateModal"
        >
          <PlusCircle :size="14" />
          <span>Tambah User</span>
        </button>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <div class="relative min-w-[260px] max-w-md flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="search"
              type="text"
              aria-label="Cari user"
              placeholder="Cari username, email, atau status..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>

          <label for="user-status-filter" class="sr-only">Status</label>
          <select
            id="user-status-filter"
            v-model="statusFilter"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="">Semua Status</option>
            <option
              v-for="status in refStatuses"
              :key="status.id"
              :value="status.id"
            >
              {{ status.name }}
            </option>
          </select>
        </div>
      </div>

      <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
        <span>Data user gagal dimuat.</span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
          @click="loadUsers"
        >
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Username</th>
              <th class="px-5 py-3">Email</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="4" class="px-5 py-8 text-center text-slate-400">
                Memuat data user...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="user in users"
                :key="user.id_user"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ user.username }}</td>
                <td class="px-5 py-3.5 text-slate-600">{{ user.email || '-' }}</td>
                <td class="px-5 py-3.5">
                  <span
                    :class="user.status === 1 ? 'inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-medium bg-green-50 text-green-700 border border-green-200' : 'inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-medium bg-red-50 text-red-700 border border-red-200'"
                  >
                    {{ user.status === 1 ? 'Aktif' : 'Non-aktif' }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <button
                    class="px-2 py-1 mr-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openRoleModal(user)"
                  >
                    Atur Role
                  </button>
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-bmis-primary border border-bmis-primary hover:bg-bmis-primary/10 transition-colors cursor-pointer"
                    @click="openEditModal(user)"
                  >
                    Edit
                  </button>
                  <button
                    class="px-2 py-1 rounded-md text-xs font-medium text-red-600 border border-red-200 hover:bg-red-200 transition-colors cursor-pointer"
                    @click="deleteUserConfirm(user.id_user)"
                  >
                    Hapus
                  </button>
                </td>
              </tr>

              <tr v-if="users.length === 0">
                <td colspan="4" class="px-5 py-10 text-center">
                  <p class="text-slate-500 font-medium">Tidak ada user yang cocok dengan filter.</p>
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
        <span v-if="total === 0">Menampilkan 0 dari 0 user</span>
        <span v-else>Menampilkan {{ rangeStart }}-{{ rangeEnd }} dari {{ total }} user</span>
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

    <FormModal :is-open="showModal" :title="modalTitle" @submit="saveUser" @cancel="closeModal">
      <div class="space-y-1.5">
        <label for="user-username" class="block text-xs font-bold text-slate-700">Username <span class="text-rose-500">*</span></label>
        <input id="user-username" v-model="userForm.username" type="text" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="user-email" class="block text-xs font-bold text-slate-700">Email</label>
        <input id="user-email" v-model="userForm.email" type="email" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="user-status" class="block text-xs font-bold text-slate-700">Status</label>
        <select id="user-status" v-model.number="userForm.status" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]">
          <option :value="1">Aktif</option>
          <option :value="0">Non-aktif</option>
        </select>
      </div>
      <div class="space-y-1.5">
        <label for="user-identitas" class="block text-xs font-bold text-slate-700">ID Identitas</label>
        <input id="user-identitas" v-model="userForm.id_identitas" type="text" placeholder="UUID pegawai" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label for="user-passwd" class="block text-xs font-bold text-slate-700">
          Password <span v-if="userId === 0" class="text-rose-500">*</span>
        </label>
        <input id="user-passwd" v-model="userForm.passwd" type="password" :required="userId === 0" :placeholder="userId === 0 ? 'Password baru' : 'Kosongkan jika tidak diubah'" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
    </FormModal>

    <FormModal
      :is-open="roleModalOpen"
      :title="`Atur Role - ${roleModalUser?.username ?? ''}`"
      submit-text="Simpan Role"
      :is-submitting="savingRoles"
      @submit="saveUserRoles"
      @cancel="closeRoleModal"
    >
      <div class="sm:col-span-2 space-y-2">
        <p class="text-xs text-slate-500">Centang role yang dimiliki user.</p>
        <div v-if="roleModalLoading" class="px-3 py-6 text-center text-xs text-slate-400">Memuat role...</div>
        <div v-else-if="roleModalError" role="alert" class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700">
          {{ roleModalError }}
        </div>
        <div v-else-if="roleOptions.length === 0" class="px-3 py-6 text-center text-xs text-slate-400">Belum ada role tersedia.</div>
        <div v-else class="grid gap-2 sm:grid-cols-2 max-h-64 overflow-y-auto">
          <label
            v-for="role in roleOptions"
            :key="role.id"
            class="flex items-center gap-2 rounded-lg border border-slate-200 px-3 py-2 text-xs text-slate-700 cursor-pointer hover:bg-slate-50"
          >
            <input v-model="selectedRoleIds" type="checkbox" :value="role.id" class="rounded border-slate-300" />
            <span class="font-semibold">{{ role.name }}</span>
            <span class="text-slate-400">({{ role.guard_name }})</span>
          </label>
        </div>
      </div>
    </FormModal>
  </div>
</template>