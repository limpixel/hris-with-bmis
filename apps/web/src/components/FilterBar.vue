<template>
  <div class="filter-toolbar bg-surface-subtle border-t border-line-soft p-6">
    <div class="flex gap-4 items-center flex-1">
      <!-- Search -->
      <BaseInput
        :model-value="searchQuery" @update:searchQuery="searchQuery = $event"
        placeholder="Cari nama karyawan atau NIK..."
        :icon="['fa', 'fa-search']"
        class="w-full md:w-96"
      />

      <!-- Dropdowns -->
      <div class="flex gap-2 flex-wrap">
          <BaseSelect
            :model-value="selectedJenisCuti" @update:selectedJenisCuti="selectedJenisCuti = $event"
            :options="jenisCutiOptions"
            label="Semua Jenis Cuti"
        />
        <BaseSelect
          :options="divisiOptions"
          label="Semua Divisi"
        />
        <BaseSelect
          :options="bulanOptions"
          label="Semua Bulan (tahun ini)"
        />
      </div>

      <!-- Filter Button -->
      <BaseButton variant="secondary">Filter</BaseButton>
    </div>
  </div>
</template>

<script setup>
defineProps({
  searchQuery: {
    type: String,
    default: ''
  },
  selectedJenisCuti: {
    type: String,
    default: ''
  },
  selectedDivisi: {
    type: String,
    default: ''
  },
  selectedBulan: {
    type: String,
    default: ''
  }
})

defineEmits(['update:searchQuery', 'update:selectedJenisCuti', 'update:selectedDivisi', 'update:selectedBulan'])

defineOptions({
  // TablePagination akan merender Tombol prev/next, info jumlah, dll
})
</script>