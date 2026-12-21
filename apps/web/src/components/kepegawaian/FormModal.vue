<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue';
import { X } from 'lucide-vue-next';

const props = withDefaults(
  defineProps<{
    isOpen: boolean;
    title: string;
    submitText?: string;
    cancelText?: string;
    isSubmitting?: boolean;
    novalidate?: boolean;
  }>(),
  {
    submitText: 'Simpan',
    cancelText: 'Batal',
    isSubmitting: false,
    novalidate: false,
  },
);

const emit = defineEmits<{
  (e: 'submit'): void;
  (e: 'cancel'): void;
}>();

const panelRef = ref<HTMLElement | null>(null);
const titleId = `modal-title-${useId()}`;

const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && props.isOpen) emit('cancel');
};

const focusFirstField = () => {
  nextTick(() => {
    panelRef.value?.querySelector<HTMLElement>('input, select, textarea')?.focus();
  });
};

watch(
  () => props.isOpen,
  (isOpen) => {
    if (isOpen) {
      window.addEventListener('keydown', handleKeyDown);
      focusFirstField();
    } else {
      window.removeEventListener('keydown', handleKeyDown);
    }
  },
  { immediate: true },
);

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeyDown);
});
</script>

<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
      @click.self="emit('cancel')"
    >
      <div
        ref="panelRef"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        class="bg-white rounded-2xl border border-slate-200 shadow-xl max-w-2xl w-full max-h-[90vh] overflow-y-auto"
      >
        <div class="flex items-center justify-between gap-3 px-5 py-4 border-b border-slate-100">
          <h2 :id="titleId" class="text-sm font-bold text-slate-800">{{ title }}</h2>
          <button
            type="button"
            class="p-1.5 rounded-lg text-slate-400 hover:text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
            aria-label="Tutup"
            @click="emit('cancel')"
          >
            <X :size="18" />
          </button>
        </div>

        <form :novalidate="novalidate" @submit.prevent="emit('submit')">
          <div class="p-5 grid gap-4 sm:grid-cols-2">
            <slot />
          </div>

          <div class="px-5 py-4 border-t border-slate-100 flex items-center justify-end gap-2.5">
            <button
              type="button"
              class="px-4 py-2 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-semibold transition-colors cursor-pointer"
              @click="emit('cancel')"
            >
              {{ cancelText }}
            </button>
            <button
              type="submit"
              :disabled="isSubmitting"
              class="px-4 py-2 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold transition-colors cursor-pointer disabled:opacity-60 disabled:cursor-not-allowed"
            >
              {{ isSubmitting ? 'Menyimpan...' : submitText }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>
