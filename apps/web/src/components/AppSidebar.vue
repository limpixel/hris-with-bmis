<script setup lang="ts">
import { ref, type Component } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useFeatureFlag } from '@/features/feature-flags/composables/useFeatureFlag';
import {
  LayoutDashboard,
  Clock,
  CalendarDays,
  Users,
  ChevronDown,
  CalendarRange,
  ArrowRightLeft,
  Timer,
  Briefcase,
  Settings,
  MapPin,
  Shield,
  SlidersHorizontal,
  Check,
  FileText,
  Banknote,
  AlertCircle,
  Award,
} from 'lucide-vue-next';

const route = useRoute();
const router = useRouter();

interface NavItem {
  label: string;
  path?: string;
  icon: Component;
  children?: NavChild[];
}

interface NavChild {
  label: string;
  path?: string;
  icon: Component;
  children?: NavChild[];
}

const nav: NavItem[] = [
  { label: 'Dashboard', path: '/', icon: LayoutDashboard },
  { label: 'Kehadiran', path: '/kehadiran', icon: Clock },
  { label: 'Cuti', path: '/cuti', icon: CalendarDays },
  {
    label: 'Roster',
    icon: Users,
    children: [
      { label: 'Jadwal Kerja', path: '/roster/jadwal-kerja', icon: CalendarRange },
      { label: 'Tukar Shift', path: '/roster/tukar-shift', icon: ArrowRightLeft },
    ],
  },
  { label: 'Lembur', path: '/lembur', icon: Timer },
  {
    label: 'Payroll',
    icon: Briefcase,
    children: [
      { label: 'Setup Parameter', path: '/parameter-perhitungan', icon: Settings },
      { label: 'Mapping Gaji', path: '/payroll/mapping-gaji', icon: MapPin },
      { label: 'Ekstraksi Data', path: '/payroll/ekstraksi-data', icon: CalendarDays },
      { label: 'Validasi & Approval', path: '/payroll/validasi-approval', icon: Shield },
      { label: 'Parameter Berbasis Ekstraksi', path: '/payroll/parameter-berbasis-ekstraksi', icon: SlidersHorizontal },
      { label: 'Payslip Pegawai', path: '/payroll/payslip-pegawai', icon: FileText },
      { label: 'Pembayaran Payroll', path: '/payroll/pembayaran-payroll', icon: Banknote },
      { label: 'Log Trigger', path: '/payroll/log-trigger-payroll', icon: AlertCircle },
      { label: 'Penutupan Tahun', path: '/payroll/penutupan-akhir-tahun', icon: Award },
    ],
  },
];

const isActive = (path?: string) =>
  !!path && (route.path === path || (path !== '/' && route.path.startsWith(path + '/')));

// Berlaku untuk grup di level mana pun: tetap ter-highlight kalau salah satu
// anaknya (langsung atau di dalam sub-grup) sedang aktif.
const containsActive = (node: NavItem): boolean =>
  isActive(node.path) || !!node.children?.some((c) => containsActive(c));

const isParentActive = (item: NavItem) => containsActive(item);

// Semua grup (termasik sub-grup seperti "Setup Parameter") tampil terbuka
// secara default, konsisten dengan perilaku Roster/Payroll sebelumnya.
// Tinggal ditutup manual per pengguna.
const collectGroupLabels = (items: Array<NavItem>): string[] =>
  items.flatMap((item) =>
    item.children ? [item.label, ...collectGroupLabels(item.children)] : []
  );
const openGroups = ref<Set<string>>(new Set(collectGroupLabels(nav)));
const isOpen = (label: string) => openGroups.value.has(label);
const toggleGroup = (label: string) => {
  if (openGroups.value.has(label)) openGroups.value.delete(label);
  else openGroups.value.add(label);
};

const { enabled: bugReportEnabled } = useFeatureFlag('bug_report');

const goTo = (path?: string) => {
  if (path) router.push(path);
};
</script>

<template>
  <aside class="fixed inset-y-0 left-0 z-40 flex h-screen w-64 flex-col border-r border-line bg-white">
    <!-- Logo -->
    <div class="flex h-16 shrink-0 items-center border-b border-line px-5">
      <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-[#0084c4] text-sm font-black text-white">
        H
      </div>
    </div>

    <!-- Navigasi -->
    <nav class="flex-1 space-y-0.5 overflow-y-auto px-3 py-4">
      <template v-for="item in nav" :key="item.label">
        <!-- Item tanpa submenu -->
        <button
          v-if="!item.children"
          type="button"
          @click="goTo(item.path)"
          class="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors"
          :class="
            isActive(item.path)
              ? 'bg-[#0084c4]/10 text-[#0084c4] font-semibold'
              : 'text-slate-600 hover:bg-surface-subtle'
          "
        >
          <component
            :is="item.icon"
            :size="17"
            :class="isActive(item.path) ? 'text-[#0084c4]' : 'text-slate-400'"
          />
          {{ item.label }}
        </button>

        <!-- Item dengan submenu (Roster, Payroll) -->
        <div v-else>
          <button
            type="button"
            @click="toggleGroup(item.label)"
            class="flex w-full items-center justify-between rounded-lg px-3 py-2.5 text-sm font-medium transition-colors"
            :class="isParentActive(item) ? 'text-[#0084c4]' : 'text-slate-600 hover:bg-surface-subtle'"
          >
            <span class="flex items-center gap-3">
              <component
                :is="item.icon"
                :size="17"
                :class="isParentActive(item) ? 'text-[#0084c4]' : 'text-slate-400'"
              />
              {{ item.label }}
            </span>
            <ChevronDown
              :size="14"
              class="shrink-0 text-slate-400 transition-transform"
              :class="isOpen(item.label) ? 'rotate-180' : ''"
            />
          </button>

          <div v-show="isOpen(item.label)" class="ml-[1.35rem] mt-0.5 space-y-0.5 border-l border-line pl-3.5">
            <template v-for="child in item.children" :key="child.label">
              <!-- Anak tanpa submenu (leaf) -->
              <button
                v-if="!child.children"
                type="button"
                @click="goTo(child.path)"
                class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-[13px] font-medium transition-colors"
                :class="
                  isActive(child.path)
                    ? 'bg-[#0084c4]/10 text-[#0084c4] font-semibold'
                    : 'text-slate-500 hover:bg-surface-subtle'
                "
              >
                <component
                  :is="child.icon"
                  :size="14"
                  :class="isActive(child.path) ? 'text-[#0084c4]' : 'text-slate-400'"
                />
                {{ child.label }}
              </button>

              <!-- Anak dengan submenu sendiri (mis. Setup Parameter) -->
              <div v-else>
                <button
                  type="button"
                  @click="toggleGroup(child.label)"
                  class="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-[13px] font-medium transition-colors"
                  :class="containsActive(child) ? 'text-[#0084c4]' : 'text-slate-500 hover:bg-surface-subtle'"
                >
                  <span class="flex items-center gap-2">
                    <component
                      :is="child.icon"
                      :size="14"
                      :class="containsActive(child) ? 'text-[#0084c4]' : 'text-slate-400'"
                    />
                    {{ child.label }}
                  </span>
                  <ChevronDown
                    :size="12"
                    class="shrink-0 text-slate-400 transition-transform"
                    :class="isOpen(child.label) ? 'rotate-180' : ''"
                  />
                </button>

                <div v-show="isOpen(child.label)" class="ml-[1.1rem] mt-0.5 space-y-0.5 border-l border-line pl-3">
                  <button
                    v-for="grandchild in child.children"
                    :key="grandchild.path"
                    type="button"
                    @click="goTo(grandchild.path)"
                    class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-xs font-medium transition-colors"
                    :class="
                      isActive(grandchild.path)
                        ? 'bg-[#0084c4]/10 text-[#0084c4] font-semibold'
                        : 'text-slate-500 hover:bg-surface-subtle'
                    "
                  >
                    <component
                      :is="grandchild.icon"
                      :size="13"
                      :class="isActive(grandchild.path) ? 'text-[#0084c4]' : 'text-slate-400'"
                    />
                    {{ grandchild.label }}
                  </button>
                </div>
              </div>
            </template>
          </div>
        </div>
      </template>
    </nav>

    <!-- User -->
    <div class="shrink-0 border-t border-line p-3">
      <div class="flex items-center gap-2.5 rounded-lg px-2 py-2 transition-colors hover:bg-surface-subtle">
        <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-slate-200 text-xs font-bold text-slate-700">
          A
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-xs font-semibold text-ink-heading">Admin HRIS</p>
          <p class="truncate text-[10px] text-slate-500">admin@hris.local</p>
        </div>
      </div>

      <!-- Tombol laporan bug hanya tampil jika fitur aktif -->
      <button
        v-if="bugReportEnabled"
        type="button"
        @click="goTo('/bug-report')"
        class="mt-2 flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors"
        style="background: #f3f4f6; color: #3f3f3f;"
      >
        <Check :size="14" class="shrink-0" />
        <span>Laporkan bug ke Admin HRIS</span>
      </button>
    </div>
  </aside>
</template>