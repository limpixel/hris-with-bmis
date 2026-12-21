<script setup lang="ts">
import CrudTabsPage from '../../components/payroll/CrudTabsPage.vue';
import { pascaTabs } from '../../config/payrollCrudConfigs';
</script>

<template>
  <CrudTabsPage
    title="Pasca Penggajian"
    subtitle="Kelola pinjaman, periode & run payroll, item gaji, slip gaji, pembayaran, approval, dan log."
    :tabs="pascaTabs"
  />
</template>
