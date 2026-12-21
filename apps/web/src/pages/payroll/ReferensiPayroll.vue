<script setup lang="ts">
import CrudTabsPage from '../../components/payroll/CrudTabsPage.vue';
import { referenceTabs } from '../../config/payrollCrudConfigs';
</script>

<template>
  <CrudTabsPage
    title="Referensi Payroll"
    subtitle="Kelola referensi skema gaji, level jabatan, komponen, hari libur, dan aturan payroll."
    :tabs="referenceTabs"
  />
</template>
