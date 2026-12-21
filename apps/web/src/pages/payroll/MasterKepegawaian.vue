<script setup lang="ts">
import CrudTabsPage from '../../components/payroll/CrudTabsPage.vue';
import { masterTabs } from '../../config/payrollCrudConfigs';
</script>

<template>
  <CrudTabsPage
    title="Master Kepegawaian"
    subtitle="Kelola data induk karyawan, orang, identitas, kantor, posisi, eselon, golongan, penempatan, status, keluarga, dan rekening bank."
    :tabs="masterTabs"
  />
</template>
