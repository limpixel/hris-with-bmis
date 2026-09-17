<script setup lang="ts">
import { useReadiness } from '../composables/useReadiness'

const { data, error, isPending, isFetching, refetch } = useReadiness()

function refresh() {
  // refetch never rejects by default; failures surface through `error`.
  void refetch()
}
</script>

<template>
  <section class="status" aria-labelledby="system-status-title">
    <h1 id="system-status-title">Status sistem</h1>

    <p v-if="isPending">Memeriksa layanan…</p>

    <p v-else-if="error" role="alert">
      Respons server tidak sesuai kontrak API. Hubungi tim pengembang.
    </p>

    <template v-else-if="data">
      <template v-if="data.status === 'ready'">
        <p class="status__badge status__badge--ok">Semua layanan berjalan</p>
        <ul>
          <li v-for="name in data.dependencies" :key="name">{{ name }}: ok</li>
        </ul>
      </template>

      <template v-else-if="data.status === 'not_ready'">
        <p class="status__badge status__badge--warn" role="status">
          Sebagian layanan tidak tersedia
        </p>
        <ul>
          <li v-for="name in data.failing" :key="name">{{ name }}: tidak tersedia</li>
        </ul>
        <p v-if="data.requestId" class="status__meta">ID permintaan: {{ data.requestId }}</p>
      </template>

      <template v-else>
        <p class="status__badge status__badge--error" role="alert">API tidak dapat dihubungi</p>
        <p>{{ data.message }}</p>
      </template>
    </template>

    <button type="button" :disabled="isFetching" @click="refresh">
      {{ isFetching ? 'Memeriksa…' : 'Periksa ulang' }}
    </button>
  </section>
</template>

<style scoped>
.status {
  display: grid;
  gap: 0.75rem;
  max-width: 32rem;
}

.status__badge {
  font-weight: 600;
}

.status__badge--ok {
  color: #166534;
}

.status__badge--warn {
  color: #92400e;
}

.status__badge--error {
  color: #b91c1c;
}

.status__meta {
  font-size: 0.875rem;
  color: #525252;
}

button {
  justify-self: start;
}
</style>
