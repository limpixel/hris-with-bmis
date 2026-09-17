<script setup lang="ts">
import { computed, ref } from 'vue'

import { useFeatureFlag } from '@/features/feature-flags/composables/useFeatureFlag'
import { useCreateBugReport } from '../composables/useCreateBugReport'
import type { BugReportField } from '../types'

const { enabled, isPending: isLoadingFlag } = useFeatureFlag('bug_report')
const { mutate, data: result, error, isPending: isSending } = useCreateBugReport()

const title = ref('')
const description = ref('')

const fieldErrors = computed<Partial<Record<BugReportField, string>>>(() =>
  result.value?.status === 'invalid' ? result.value.fieldErrors : {},
)

function submit() {
  mutate(
    { title: title.value, description: description.value },
    {
      onSuccess: (outcome) => {
        if (outcome.status !== 'created') return
        title.value = ''
        description.value = ''
      },
    },
  )
}
</script>

<template>
  <section class="bug-report" aria-labelledby="bug-report-heading">
    <h1 id="bug-report-heading">Laporkan bug</h1>

    <p v-if="isLoadingFlag">Memuat…</p>

    <p v-else-if="!enabled">Fitur pelaporan bug tidak tersedia.</p>

    <form v-else class="bug-report__form" novalidate @submit.prevent="submit">
      <div class="field">
        <label for="bug-report-title">Judul</label>
        <input
          id="bug-report-title"
          v-model="title"
          type="text"
          :aria-invalid="fieldErrors.title ? 'true' : undefined"
          :aria-describedby="fieldErrors.title ? 'bug-report-title-error' : undefined"
        />
        <p v-if="fieldErrors.title" id="bug-report-title-error" class="field__error">
          {{ fieldErrors.title }}
        </p>
      </div>

      <div class="field">
        <label for="bug-report-description">Deskripsi</label>
        <textarea
          id="bug-report-description"
          v-model="description"
          rows="6"
          :aria-invalid="fieldErrors.description ? 'true' : undefined"
          :aria-describedby="fieldErrors.description ? 'bug-report-description-error' : undefined"
        />
        <p v-if="fieldErrors.description" id="bug-report-description-error" class="field__error">
          {{ fieldErrors.description }}
        </p>
      </div>

      <button type="submit" :disabled="isSending">
        {{ isSending ? 'Mengirim…' : 'Kirim laporan' }}
      </button>
    </form>

    <p v-if="error" role="alert">
      Respons server tidak sesuai kontrak API. Hubungi tim pengembang.
    </p>

    <template v-else-if="result">
      <p v-if="result.status === 'created'" role="status">
        Terima kasih, laporan terkirim. ID laporan: {{ result.id }}
      </p>

      <p v-else-if="result.status === 'disabled'" role="alert">
        Fitur pelaporan bug sedang dinonaktifkan.
      </p>

      <div v-else-if="result.status === 'failed'" role="alert">
        <p>Laporan gagal dikirim.</p>
        <p>{{ result.message }}</p>
        <p v-if="result.requestId" class="bug-report__meta">
          ID permintaan: {{ result.requestId }}
        </p>
      </div>
    </template>
  </section>
</template>

<style scoped>
.bug-report {
  display: grid;
  gap: 0.75rem;
  max-width: 32rem;
}

.bug-report__form {
  display: grid;
  gap: 1rem;
}

.field {
  display: grid;
  gap: 0.25rem;
}

.field__error {
  color: #b91c1c;
}

.bug-report__meta {
  font-size: 0.875rem;
  color: #525252;
}

button {
  justify-self: start;
}
</style>
