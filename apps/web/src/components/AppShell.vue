<template>
  <div class="flex h-screen w-screen overflow-hidden bg-page">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content -->
    <div class="ml-64 flex min-w-0 flex-1 flex-col">
      <!-- Top AppBar -->
      <AppTopbar />

      <!-- Page Content -->
      <div class="flex-1 overflow-y-auto p-8 md:p-12">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import AppSidebar from './AppSidebar.vue'
import AppTopbar from './AppTopbar.vue'
</script>
