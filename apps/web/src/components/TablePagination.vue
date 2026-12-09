<template>
  <div class="pagination-container bg-surface-subtle border-t border-line-soft p-6">
    <div class="flex items-center justify-between w-full">
      <!-- Info Jumlah -->
      <span class="text-caption text-ink-muted">Menampilkan 1–10 dari 27 riwayat cuti</span>

      <!-- Navigasi Halaman -->
      <div class="flex gap-1">
        <BaseButton
          variant="ghost"
          class="pagination-btn"
          @click="prevPage"
          :disabled="currentPage === 1"
        >
          <svg
            class="w-5 h-5"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              class="stroke-2"
              d="M15 19l-7-7 7-7"
            />
          </svg>
        </BaseButton>

        <template v-for="page in pageNumbers" :key="page">
          <BaseButton
            variant="ghost"
            class="pagination-btn"
            :class="{ 'pagination-btn-active': page === currentPage }"
            @click="gotoPage(page)"
          >
            {{ page }}
          </BaseButton>
        </template>

        <BaseButton
          variant="ghost"
          class="pagination-btn"
          @click="nextPage"
          :disabled="currentPage >= totalPages"
        >
          <svg
            class="w-5 h-5"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              class="stroke-2"
              d="M9 5l7 7-7 7"
            />
          </svg>
        </BaseButton>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  currentPage: {
    type: Number,
    default: 1
  },
  totalItems: {
    type: Number,
    default: 27
  },
  pageSize: {
    type: Number,
    default: 10
  }
})

defineEmits(['update:currentPage', 'goto'])

const totalPages = Math.ceil(totalItems / pageSize)
const pageNumbers = totalPages <= 5 ? Array.from({ length: totalPages }, (_, i) => i + 1) : []

function gotoPage(page) {
  emit('update:currentPage', page)
  emit('goto', page)
}

function prevPage() {
  if (currentPage > 1) {
    emit('update:currentPage', currentPage - 1)
  }
}

function nextPage() {
  if (currentPage < totalPages) {
    emit('update:currentPage', currentPage + 1)
  }
}
</script>

<style scoped>
.pagination-container {
  @apply rounded-card border border-line shadow-card my-4;
}

.pagination-btn {
  @apply rounded-control w-14 h-10 flex items-center justify-center text-[12px/16] text-ink-body hover:bg-surface
}

.pagination-btn-active {
  @apply bg-brand text-white
}

.pagination-btn:not(.pagination-btn-active):hover {
  @apply bg-surface
}
</style>