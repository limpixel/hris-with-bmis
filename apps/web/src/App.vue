<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { RouterLink, RouterView } from 'vue-router';

import { useFeatureFlag } from '@/features/feature-flags/composables/useFeatureFlag';

import Sidebar from './components/layout/Sidebar.vue';
import Navbar from './components/layout/Navbar.vue';
import ToastViewport from './components/payroll/ToastViewport.vue';

const route = useRoute();
const authRouteNames = ['Login', 'ForgotPassword', 'ResetLinkSent'];
const isAuthPage = computed(() => authRouteNames.includes(String(route.name)));
const { enabled: bugReportEnabled } = useFeatureFlag('bug_report');
</script>

<template>
  <ToastViewport />

  <!-- Full Screen Auth Pages -->
  <div v-if="isAuthPage" class="min-h-screen w-full bg-bmis-bg">
    <router-view />
  </div>

  <!-- Main App Layout (Authenticated BMIS Operational Pages) -->
  <div v-else-if="!route.meta.public" class="flex h-screen bg-bmis-bg overflow-hidden text-bmis-text">
    <!-- Sidebar -->
    <Sidebar />

    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col min-w-0 overflow-hidden">
      <!-- Navbar -->
      <Navbar />

      <!-- Page Content -->
      <main class="flex-1 overflow-y-auto p-6 md:p-8">
        <router-view />
      </main>
    </div>
  </div>

  <!-- Monorepo System Pages (Status Sistem & Laporkan Bug) -->
  <div v-else class="flex flex-col h-screen bg-bmis-surface">
    <header class="app-header">
      <span class="app-header__brand">HRIS</span>
      <nav class="app-nav" aria-label="Menu utama">
        <RouterLink to="/">Status sistem</RouterLink>
        <RouterLink v-if="bugReportEnabled" to="/bug-report">Laporkan bug</RouterLink>
      </nav>
    </header>
    <main class="app-main flex-1 overflow-y-auto">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.app-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1.5rem;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid #e5e5e5;
}

.app-header__brand {
  font-weight: 700;
}

.app-nav {
  display: flex;
  gap: 1rem;
}

.app-main {
  padding: 1.5rem;
}
</style>
