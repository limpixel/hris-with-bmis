<template>
  <header
    class="flex h-16 items-center justify-between border-b border-line-strong bg-surface px-8 md:px-12"
  >
    <h1 class="text-h2 text-ink-heading">HRIS Payroll</h1>

    <div class="flex items-center gap-4">
      <!-- Notifications -->
      <div class="relative">
        <button
          class="rounded-full bg-notification-red p-1 transition-colors hover:opacity-80"
          aria-label="Notifikasi merah"
        >
          <svg class="h-5 w-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path
              class="stroke-2"
              d="M3 12l2-2m6 2l2-2m7 2a9 9 0 11-18 0 9 9 0 0118 0zm-6 0a5 5 0 10-10 0 5 5 0 0110 0z"
            />
          </svg>
        </button>
      </div>

      <div class="relative">
        <button
          class="rounded-full bg-notification-yellow p-1 transition-colors hover:opacity-80"
          aria-label="Notifikasi kuning"
        >
          <svg class="h-5 w-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path
              class="stroke-2"
              d="M3 12l2-2m6 2l2-2m7 2a9 9 0 11-18 0 9 9 0 0118 0zm-6 0a5 5 0 10-10 0 5 5 0 0110 0z"
            />
          </svg>
        </button>
      </div>

      <!-- User Profile -->
      <div class="relative">
        <button
          class="flex items-center gap-2 rounded-full border border-line-strong bg-surface-subtle px-3 py-1.5 text-nav-strong hover:bg-surface"
        >
          <span
            class="flex h-8 w-8 items-center justify-center rounded-full bg-info-soft text-xs font-bold text-info"
          >
            LM
          </span>
          <span class="hidden text-sm font-medium md:inline">Lucia Maria</span>
          <svg class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path class="stroke-2" d="M19 9l-7 7-7-7" />
          </svg>
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts"></script>
