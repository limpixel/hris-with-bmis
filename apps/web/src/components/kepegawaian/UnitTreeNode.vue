<script setup lang="ts">
import { ref } from 'vue';
import { ChevronDown, ChevronRight } from 'lucide-vue-next';
import type { UnitNode } from '../../types/organization';

defineOptions({ name: 'UnitTreeNode' });

withDefaults(
  defineProps<{
    node: UnitNode;
    selectedId: string | null;
    depth?: number;
  }>(),
  { depth: 0 },
);

const emit = defineEmits<{
  (e: 'select', id: string): void;
}>();

const expanded = ref(true);
</script>

<template>
  <li
    role="treeitem"
    :aria-expanded="node.children.length ? expanded : undefined"
    :aria-selected="selectedId === node.id ? 'true' : undefined"
  >
    <div class="flex items-center gap-1 rounded-lg" :style="{ paddingLeft: `${depth * 16}px` }">
      <button
        v-if="node.children.length"
        type="button"
        class="p-1 rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-600 transition-colors cursor-pointer"
        :aria-label="`${expanded ? 'Ciutkan' : 'Buka'} ${node.name}`"
        @click="expanded = !expanded"
      >
        <ChevronDown v-if="expanded" :size="14" />
        <ChevronRight v-else :size="14" />
      </button>
      <span v-else class="w-6" />

      <button
        type="button"
        :aria-label="`Pilih unit ${node.name}`"
        class="flex-1 flex items-center justify-between gap-2 px-2 py-2 rounded-lg text-left transition-colors cursor-pointer"
        :class="selectedId === node.id ? 'bg-blue-50 text-bmis-primary' : 'text-slate-700 hover:bg-slate-50'"
        @click="emit('select', node.id)"
      >
        <span class="min-w-0">
          <span class="block text-xs font-semibold truncate">{{ node.name }}</span>
          <span class="block text-[10px] text-slate-400">{{ node.unitTypeName }}</span>
        </span>
        <span
          v-if="!node.isActive"
          class="shrink-0 px-1.5 py-0.5 rounded text-[10px] font-semibold bg-slate-100 text-slate-500"
        >
          Nonaktif
        </span>
      </button>
    </div>

    <ul v-if="node.children.length" v-show="expanded" role="group" class="space-y-0.5">
      <UnitTreeNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :selected-id="selectedId"
        :depth="depth + 1"
        @select="emit('select', $event)"
      />
    </ul>
  </li>
</template>
