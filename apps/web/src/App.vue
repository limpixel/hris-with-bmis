<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'

const route = useRoute()
const showChrome = computed(() => !route.meta.hideChrome)
</script>

<template>
  

  <main class="app-main" :class="{ 'app-main--bare': !showChrome }">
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

.app-main--bare {
  padding: 0;
}
</style>