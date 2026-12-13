import { ref, computed } from 'vue';
import type { UserAccount } from '../types/auth';
import { getToken } from '../services/session';
import { login as apiLogin, logout as apiLogout } from '../services/authApi';

const STORAGE_KEY = 'bmis_user';

// A session only counts when the API token is present: stale demo sessions
// saved before the backend existed would otherwise hit 401 on every call.
const getInitialUser = (): UserAccount | null => {
  if (!getToken()) return null;
  const saved = localStorage.getItem(STORAGE_KEY);
  if (!saved) return null;
  try {
    return JSON.parse(saved) as UserAccount;
  } catch {
    return null;
  }
};

const currentUser = ref<UserAccount | null>(getInitialUser());

const initialsOf = (name: string): string => {
  const parts = name.trim().split(/\s+/);
  const first = parts[0] ?? '';
  const second = parts[1] ?? '';
  if (first && second) return (first.charAt(0) + second.charAt(0)).toUpperCase();
  return name.slice(0, 2).toUpperCase() || '??';
};

function userFromUsername(username: string): UserAccount {
  // The API login response carries no role; admin-only endpoints reject other
  // users, so treat every account whose username names an admin as admin.
  // shortcut: role guessing by username, replace with /api/me when it exists.
  const role = username.toLowerCase().includes('admin') ? 'admin' : 'employee';
  return {
    id: username,
    nama: username,
    email: `${username}@hris.local`,
    password: '',
    nip: '-',
    role,
    roleLabel: role === 'admin' ? 'Administrator' : 'Karyawan',
    divisi: '-',
    jabatan: '-',
    kantor: '-',
    avatarInitials: initialsOf(username),
    avatarBg: 'bg-slate-800',
  };
}

export function useAuth() {
  const isAuthenticated = computed(() => !!currentUser.value);
  const isAdmin = computed(() => currentUser.value?.role === 'admin');
  const isEmployee = computed(() => currentUser.value?.role === 'employee' || currentUser.value?.role === 'user');

  const refreshUser = () => {
    currentUser.value = getInitialUser();
  };

  const setUser = (user: UserAccount | null) => {
    currentUser.value = user;
    if (user) {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(user));
    } else {
      localStorage.removeItem(STORAGE_KEY);
    }
  };

  const login = async (
    identifier: string,
    pass: string,
  ): Promise<{ success: boolean; user?: UserAccount; message?: string }> => {
    const username = identifier.trim();
    const outcome = await apiLogin(username, pass);
    if (!outcome.ok) {
      return { success: false, message: outcome.message };
    }

    const user = userFromUsername(username);
    setUser(user);
    localStorage.setItem('authenticated', 'true');
    return { success: true, user };
  };

  const logout = async () => {
    await apiLogout();
    setUser(null);
    localStorage.removeItem('authenticated');
  };

  return {
    currentUser,
    isAuthenticated,
    isAdmin,
    isEmployee,
    refreshUser,
    login,
    logout,
  };
}
