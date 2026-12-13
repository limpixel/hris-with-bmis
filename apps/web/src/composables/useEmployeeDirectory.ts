import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { EmployeeListItem, EmployeeReferences } from '../types/employee';
import { employeeApi } from '../services/employeeApi';

export const EMPLOYEE_PAGE_SIZE = 10;

export function useEmployeeDirectory() {
  const search = ref('');
  const debouncedSearch = ref('');
  const unitId = ref('');
  const statusId = ref('');
  const typeId = ref('');
  const page = ref(1);
  const employees = ref<EmployeeListItem[]>([]);
  const total = ref(0);
  const loading = ref(true);
  const error = ref('');
  const references = ref<EmployeeReferences | null>(null);

  let debounceTimer: ReturnType<typeof setTimeout> | undefined;
  let requestId = 0;

  watch(search, (value) => {
    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      debouncedSearch.value = value;
    }, 250);
  });

  onBeforeUnmount(() => {
    if (debounceTimer) clearTimeout(debounceTimer);
    requestId += 1;
  });

  const load = async (): Promise<void> => {
    const current = ++requestId;
    loading.value = true;
    error.value = '';
    try {
      const result = await employeeApi.listEmployees({
        search: debouncedSearch.value,
        unitId: unitId.value,
        statusId: statusId.value,
        typeId: typeId.value,
        page: page.value,
        pageSize: EMPLOYEE_PAGE_SIZE,
      });
      if (current !== requestId) return;

      const lastPage = Math.max(1, Math.ceil(result.total / EMPLOYEE_PAGE_SIZE));
      if (page.value > lastPage) {
        page.value = lastPage;
        return;
      }

      employees.value = result.data;
      total.value = result.total;
    } catch {
      if (current !== requestId) return;
      error.value = 'Data pegawai gagal dimuat.';
    } finally {
      if (current === requestId) loading.value = false;
    }
  };

  watch([debouncedSearch, unitId, statusId, typeId], () => {
    if (page.value !== 1) {
      page.value = 1;
      return;
    }
    void load();
  });

  watch(page, () => {
    void load();
  });

  onMounted(async () => {
    try {
      references.value = await employeeApi.getReferences();
    } catch {
      // The directory error state covers a failed load; references stay empty.
    }
    await load();
  });

  const totalPages = computed(() => Math.max(1, Math.ceil(total.value / EMPLOYEE_PAGE_SIZE)));
  const rangeStart = computed(() =>
    total.value === 0 ? 0 : (page.value - 1) * EMPLOYEE_PAGE_SIZE + 1,
  );
  const rangeEnd = computed(() =>
    total.value === 0 ? 0 : Math.min(page.value * EMPLOYEE_PAGE_SIZE, total.value),
  );
  const isFiltering = computed(
    () =>
      search.value.trim() !== '' ||
      unitId.value !== '' ||
      statusId.value !== '' ||
      typeId.value !== '',
  );

  const clearSearch = (): void => {
    if (debounceTimer) clearTimeout(debounceTimer);
    search.value = '';
    debouncedSearch.value = '';
  };

  const resetFilters = (): void => {
    if (debounceTimer) clearTimeout(debounceTimer);
    search.value = '';
    debouncedSearch.value = '';
    unitId.value = '';
    statusId.value = '';
    typeId.value = '';
    page.value = 1;
  };

  return {
    search,
    debouncedSearch,
    unitId,
    statusId,
    typeId,
    page,
    employees,
    total,
    loading,
    error,
    references,
    totalPages,
    rangeStart,
    rangeEnd,
    isFiltering,
    clearSearch,
    resetFilters,
    retry: load,
  };
}
