<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import BaseButton from '@/components/BaseButton.vue'
import BaseInput from '@/components/BaseInput.vue'
import { useLogin } from '../composables/useLogin'
import { saveToken } from '../session'

const router = useRouter()
const route = useRoute()
const { mutate, isPending } = useLogin()

const username = ref('')
const password = ref('')
const submitted = ref(false)
const serverError = ref('')
const requestId = ref<string | null>(null)

const errors = computed(() => ({
  username: submitted.value && !username.value.trim() ? 'Nama pengguna wajib diisi.' : '',
  password: submitted.value && !password.value ? 'Kata sandi wajib diisi.' : '',
}))

function submit() {
  submitted.value = true
  serverError.value = ''
  requestId.value = null
  if (errors.value.username || errors.value.password) return

  mutate(
    { username: username.value.trim(), password: password.value },
    {
      onSuccess: (result) => {
        if (result.status === 'invalid-credentials') {
          serverError.value = 'Nama pengguna atau kata sandi salah.'
          return
        }
        if (result.status === 'unavailable') {
          serverError.value = 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'
          return
        }
        if (result.status === 'failed') {
          serverError.value = 'Terjadi kesalahan saat masuk. Coba lagi.'
          requestId.value = result.requestId
          return
        }
        saveToken(result.token)
        void router.push(safeRedirect(route.query.redirect))
      },
    },
  )
}

function safeRedirect(value: unknown): string {
  return typeof value === 'string' && value.startsWith('/') && !value.startsWith('//') ? value : '/'
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-page p-6">
    <div class="w-full max-w-md">
      <div class="mb-8 text-center">
        <span
          class="mx-auto flex h-12 w-12 items-center justify-center rounded-card bg-brand text-lg font-bold text-white"
        >
          HR
        </span>
        <h1 class="mt-4 text-h1 text-ink-heading">Masuk ke HRIS</h1>
        <p class="mt-1 text-sm text-ink-muted">Gunakan akun HRIS Anda untuk melanjutkan.</p>
      </div>

      <div class="rounded-card border border-line bg-surface p-8 shadow-card">
        <form class="space-y-5" novalidate @submit.prevent="submit">
          <div>
            <label for="login-username" class="mb-2 block text-sm font-medium text-ink-strong"
              >Nama pengguna</label
            >
            <BaseInput
              id="login-username"
              v-model="username"
              placeholder="Masukkan nama pengguna"
              autocomplete="username"
              :invalid="Boolean(errors.username)"
              :aria-invalid="errors.username ? 'true' : undefined"
              :aria-describedby="errors.username ? 'login-username-error' : undefined"
            />
            <p v-if="errors.username" id="login-username-error" class="mt-1 text-xs text-danger">
              {{ errors.username }}
            </p>
          </div>

          <div>
            <label for="login-password" class="mb-2 block text-sm font-medium text-ink-strong"
              >Kata sandi</label
            >
            <BaseInput
              id="login-password"
              v-model="password"
              type="password"
              placeholder="Masukkan kata sandi"
              autocomplete="current-password"
              :invalid="Boolean(errors.password)"
              :aria-invalid="errors.password ? 'true' : undefined"
              :aria-describedby="errors.password ? 'login-password-error' : undefined"
            />
            <p v-if="errors.password" id="login-password-error" class="mt-1 text-xs text-danger">
              {{ errors.password }}
            </p>
          </div>

          <p
            v-if="serverError"
            role="alert"
            class="rounded-control border border-danger-border bg-danger-soft px-4 py-3 text-sm text-danger"
          >
            {{ serverError }}
            <span v-if="requestId" class="mt-1 block text-xs font-normal">
              ID permintaan: {{ requestId }}
            </span>
          </p>

          <BaseButton type="submit" class="w-full" :disabled="isPending">
            {{ isPending ? 'Memproses…' : 'Masuk' }}
          </BaseButton>
        </form>
      </div>

      <p class="mt-6 text-center text-xs text-ink-muted">Lupa kata sandi? Hubungi admin HRIS.</p>
    </div>
  </div>
</template>
