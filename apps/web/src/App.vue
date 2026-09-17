<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'

import { useFeatureFlag } from '@/features/feature-flags/composables/useFeatureFlag'

const { enabled: bugReportEnabled } = useFeatureFlag('bug_report')
</script>

<template>
  <header class="app-header">
    <span class="app-header__brand">HRIS</span>
    <!-- Links only, no list: pages own the list items on screen. -->
    <nav class="app-nav" aria-label="Menu utama">
      <RouterLink to="/">Status sistem</RouterLink>
      <RouterLink v-if="bugReportEnabled" to="/bug-report">Laporkan bug</RouterLink>
    </nav>
  </header>
  <main class="app-main">
    <RouterView />
  </main>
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
