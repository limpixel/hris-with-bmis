<script setup lang="ts">
import CrudTabsPage from '../../components/payroll/CrudTabsPage.vue';
import { setupGajiTabs } from '../../config/payrollCrudConfigs';
</script>

<template>
  <CrudTabsPage
    title="Setup Gaji Pegawai"
    subtitle="Mapping komponen, grade & level pegawai, komponen eselon per kantor, kontrak, BPJS, dan profil pajak."
    :tabs="setupGajiTabs"
  />
</template>
