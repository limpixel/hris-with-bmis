<script setup lang="ts">
import CrudTabsPage from '../../components/payroll/CrudTabsPage.vue';
import { parameterTabs } from '../../config/payrollCrudConfigs';
</script>

<template>
  <CrudTabsPage
    title="Parameter Perhitungan & Auto Scheduling"
    subtitle="Atur tarif BPJS, PTKP, PPh 21, TER, biaya jabatan, dan jadwal eksekusi payroll otomatis."
    :tabs="parameterTabs"
  />
</template>
