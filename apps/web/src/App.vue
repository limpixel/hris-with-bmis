<script setup lang="ts">
import { RouterView } from 'vue-router'
</script>

<template>
  <header class="app-header">HRIS</header>
  <main class="app-main">
    <RouterView />
  </main>
</template>

<style scoped>
.app-header {
  padding: 1rem 1.5rem;
  font-weight: 700;
  border-bottom: 1px solid #e5e5e5;
}

.app-main {
  padding: 1.5rem;
}
</style>
