<script setup lang="ts">
import { ChevronLeft, ChevronRight, Search, Users } from 'lucide-vue-next';
import EmployeeStatusBadge from '../../components/kepegawaian/EmployeeStatusBadge.vue';
import { useEmployeeDirectory } from '../../composables/useEmployeeDirectory';

const {
  search,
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
  resetFilters,
  retry,
} = useEmployeeDirectory();

const initials = (name: string): string =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('');
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Daftar Pegawai</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Daftar Pegawai</h1>
      <p class="text-slate-500 text-xs mb-0">Direktori pegawai dan penempatan terkininya.</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary">
            <Users :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Direktori Pegawai</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ total }} pegawai
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Data pegawai dan penempatan terakhir yang tercatat.</p>
          </div>
        </div>
      </div>

      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <div class="relative min-w-[260px] max-w-md flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="search"
              type="text"
              aria-label="Cari pegawai"
              placeholder="Cari nama, nomor pegawai, unit, atau jabatan..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
            />
          </div>

          <label for="employee-unit-filter" class="sr-only">Unit Kerja</label>
          <select
            id="employee-unit-filter"
            v-model="unitId"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="">Semua Unit</option>
            <option v-for="unit in references?.units ?? []" :key="unit.id" :value="unit.id">
              {{ unit.name }}
            </option>
          </select>

          <label for="employee-status-filter" class="sr-only">Status</label>
          <select
            id="employee-status-filter"
            v-model="statusId"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="">Semua Status</option>
            <option
              v-for="status in references?.employmentStatuses ?? []"
              :key="status.id"
              :value="status.id"
            >
              {{ status.name }}
            </option>
          </select>

          <label for="employee-type-filter" class="sr-only">Jenis Kepegawaian</label>
          <select
            id="employee-type-filter"
            v-model="typeId"
            class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
          >
            <option value="">Semua Jenis</option>
            <option
              v-for="type in references?.employmentTypes ?? []"
              :key="type.id"
              :value="type.id"
            >
              {{ type.name }}
            </option>
          </select>

          <button
            v-if="isFiltering && employees.length > 0 && !error"
            type="button"
            class="px-2.5 py-1.5 rounded-lg text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
            @click="resetFilters"
          >
            Hapus filter
          </button>
        </div>
      </div>

      <div
        v-if="error"
        role="alert"
        class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700"
      >
        <span>Data pegawai gagal dimuat.</span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
          @click="retry"
        >
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Pegawai</th>
              <th class="px-5 py-3">Unit Kerja</th>
              <th class="px-5 py-3">Jabatan</th>
              <th class="px-5 py-3">Jenis Kepegawaian</th>
              <th class="px-5 py-3">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="5" class="px-5 py-8 text-center text-slate-400">
                Memuat data pegawai...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="employee in employees"
                :key="employee.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5">
                  <div class="flex items-center gap-3">
                    <span class="w-8 h-8 rounded-full bg-blue-50 border border-blue-100 flex items-center justify-center text-[11px] font-bold text-bmis-primary">
                      {{ initials(employee.fullName) }}
                    </span>
                    <div>
                      <div class="font-semibold text-slate-900">{{ employee.fullName }}</div>
                      <div class="text-[11px] text-slate-400 font-mono">{{ employee.employeeNumber }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ employee.unitName || '-' }}</td>
                <td class="px-5 py-3.5 font-medium text-slate-900">{{ employee.positionName }}</td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-blue-50 text-bmis-primary border border-blue-200">
                    {{ employee.employmentType.name }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <EmployeeStatusBadge :status="employee.employmentStatus" />
                </td>
              </tr>

              <tr v-if="employees.length === 0">
                <td colspan="5" class="px-5 py-10 text-center">
                  <p class="text-slate-500 font-medium">Tidak ada pegawai yang cocok dengan filter.</p>
                  <button
                    v-if="isFiltering"
                    type="button"
                    class="mt-3 px-3 py-1.5 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold transition-colors cursor-pointer"
                    @click="resetFilters"
                  >
                    Hapus filter
                  </button>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>

      <div
        v-if="!error"
        class="px-5 py-3.5 border-t border-slate-100 bg-white flex flex-wrap items-center justify-between gap-3 text-xs text-slate-500"
      >
        <span v-if="total === 0">Menampilkan 0 dari 0 pegawai</span>
        <span v-else>Menampilkan {{ rangeStart }}-{{ rangeEnd }} dari {{ total }} pegawai</span>
        <div class="flex items-center gap-3">
          <span>Halaman {{ page }} dari {{ totalPages }}</span>
          <div class="flex items-center gap-1">
            <button
              type="button"
              :disabled="page === 1"
              class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
              @click="page--"
            >
              <ChevronLeft :size="13" />
              <span>Sebelumnya</span>
            </button>
            <button
              type="button"
              :disabled="page >= totalPages"
              class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
              @click="page++"
            >
              <span>Selanjutnya</span>
              <ChevronRight :size="13" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
