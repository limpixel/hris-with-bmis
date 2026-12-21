<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { ChevronDown, X } from 'lucide-vue-next';
import type { CrudOption } from '../../services/genericCrud';

const props = withDefaults(
  defineProps<{
    id?: string;
    modelValue: string;
    options: CrudOption[];
    placeholder?: string;
    loading?: boolean;
    invalid?: boolean;
  }>(),
  {
    placeholder: 'Pilih...',
    loading: false,
    invalid: false,
  },
);

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const root = ref<HTMLElement | null>(null);
const input = ref<HTMLInputElement | null>(null);
const isOpen = ref(false);
const query = ref('');

const selected = computed(() =>
  props.options.find((option) => option.value === props.modelValue),
);

const filteredOptions = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  if (!keyword) return props.options;
  return props.options.filter((option) => option.label.toLowerCase().includes(keyword));
});

const displayValue = computed(() => (isOpen.value ? query.value : selected.value?.label ?? ''));

function openList() {
  if (props.loading || isOpen.value) return;
  isOpen.value = true;
  query.value = '';
}

function closeList() {
  isOpen.value = false;
  query.value = '';
}

function select(option: CrudOption) {
  emit('update:modelValue', option.value);
  closeList();
}

function clear() {
  emit('update:modelValue', '');
  closeList();
}

function onInput(event: Event) {
  query.value = (event.target as HTMLInputElement).value;
  isOpen.value = true;
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' || event.key === 'Tab') closeList();
}

function onDocumentPointerDown(event: PointerEvent) {
  if (!root.value?.contains(event.target as Node)) closeList();
}

onMounted(() => document.addEventListener('pointerdown', onDocumentPointerDown));
onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocumentPointerDown));
</script>

<template>
  <div ref="root" class="relative">
    <input
      :id="id"
      ref="input"
      :value="displayValue"
      type="text"
      role="combobox"
      autocomplete="off"
      aria-autocomplete="list"
      :aria-expanded="isOpen"
      :aria-controls="id ? `${id}-listbox` : undefined"
      :aria-invalid="invalid || undefined"
      :placeholder="loading ? 'Memuat pilihan...' : placeholder"
      :disabled="loading"
      class="w-full px-3 py-2 pr-8 text-xs bg-white border rounded-lg focus:outline-none transition-colors disabled:bg-slate-50 disabled:text-slate-400"
      :class="invalid ? 'border-rose-300 focus:border-rose-500' : 'border-slate-200 focus:border-[#0058BE]'"
      @focus="openList"
      @click="openList"
      @input="onInput"
      @keydown="onKeydown"
    />
    <button
      v-if="modelValue && !loading"
      type="button"
      class="absolute right-2 top-1/2 -translate-y-1/2 p-0.5 text-slate-400 hover:text-slate-600 cursor-pointer"
      aria-label="Kosongkan pilihan"
      @mousedown.prevent="clear"
    >
      <X :size="12" />
    </button>
    <ChevronDown
      v-else
      :size="14"
      class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 pointer-events-none"
    />

    <div
      v-if="isOpen"
      :id="id ? `${id}-listbox` : undefined"
      role="listbox"
      class="absolute z-50 mt-1 w-full max-h-48 overflow-y-auto rounded-lg border border-slate-200 bg-white shadow-lg"
    >
      <div v-if="filteredOptions.length === 0" class="px-3 py-2 text-xs text-slate-400">
        Pilihan tidak ditemukan
      </div>
      <button
        v-for="option in filteredOptions"
        :key="option.value"
        type="button"
        role="option"
        :aria-selected="option.value === modelValue"
        class="block w-full px-3 py-2 text-left text-xs transition-colors cursor-pointer"
        :class="
          option.value === modelValue
            ? 'bg-blue-50 text-[#0058BE] font-semibold'
            : 'text-slate-700 hover:bg-slate-50'
        "
        @mousedown.prevent="select(option)"
      >
        {{ option.label }}
      </button>
    </div>
  </div>
</template>
