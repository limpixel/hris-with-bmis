import { defineStore } from 'pinia';
import { ref } from 'vue';

export const useUserStore = defineStore('user', () => {
  const statuses = ref<any[]>([]);

  async function loadStatuses() {
    if (statuses.value.length === 0) {
      statuses.value = [
        { id: '1', name: 'Aktif' },
        { id: '0', name: 'Non-aktif' },
      ];
    }
  }

  return {
    statuses,
    loadStatuses,
  };
});