<script setup lang="ts">
import {
  UiCard,
  UiButton,
  UiPagination,
  UiEmptyState,
  UiSkeleton,
  UiBadge,
  UiTable,
} from '@/components/utils'
import { ref, onMounted } from 'vue'
import { useAttendanceStore } from '@/stores/attendance'
import type { ILateStats } from '@/stores/attendance'
import type { TTableColumn } from '@/components/utils/types'
import { PhChartLineUp, PhWarning, PhCalendar, PhFunnel } from '@phosphor-icons/vue'

const attendanceStore = useAttendanceStore()

const dateFrom = ref('')
const dateTo = ref('')
const showFilters = ref(false)
const lateStats = ref<ILateStats | null>(null)
const currentPage = ref(1)
const pageSize = 20

const lateColumns: TTableColumn[] = [
  { title: 'Tanggal', data: 'date' },
  { title: 'Karyawan', data: 'user_name' },
  { title: 'Shift', data: 'shift_name' },
  { title: 'Check-in', data: 'time_in' },
  { title: 'Telat', data: 'late_minutes' },
  { title: 'Kantor', data: 'office_name' },
]

function formatDate(dateString: string): string {
  const date = new Date(dateString)
  return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}

function formatTime(timeString: string): string {
  const date = new Date(timeString)
  return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

async function applyFilters() {
  currentPage.value = 1
  const result = await attendanceStore.fetchLateStats({
    date_from: dateFrom.value || undefined,
    date_to: dateTo.value || undefined,
    page: currentPage.value,
    page_size: pageSize,
  })
  lateStats.value = result
}

function resetFilters() {
  dateFrom.value = ''
  dateTo.value = ''
  currentPage.value = 1
  attendanceStore.fetchLateStats({ page: 1, page_size: pageSize }).then((result) => {
    lateStats.value = result
  })
}

function handlePageChange(page: number) {
  currentPage.value = page
  attendanceStore
    .fetchLateStats({
      date_from: dateFrom.value || undefined,
      date_to: dateTo.value || undefined,
      page,
      page_size: pageSize,
    })
    .then((result) => {
      lateStats.value = result
    })
}

onMounted(() => {
  attendanceStore.fetchLateStats({ page: 1, page_size: pageSize }).then((result) => {
    lateStats.value = result
  })
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Statistik Keterlambatan</h1>
        <p class="mt-1 hidden text-sm text-gray-600 sm:block">Analisis keterlambatan karyawan.</p>
      </div>
      <UiButton size="sm" outline @click="showFilters = !showFilters">
        <template #icon>
          <PhFunnel class="w-4 h-4" />
        </template>
        {{ showFilters ? 'Sembunyikan' : 'Filter' }}
      </UiButton>
    </div>

    <!-- Filters -->
    <UiCard v-if="showFilters" class="mb-4">
      <div class="grid gap-4 sm:grid-cols-3">
        <div>
          <label for="late-date-from" class="block text-sm font-medium text-gray-700 mb-1"
            >Tanggal Mulai</label
          >
          <input
            id="late-date-from"
            v-model="dateFrom"
            type="date"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          />
        </div>
        <div>
          <label for="late-date-to" class="block text-sm font-medium text-gray-700 mb-1"
            >Tanggal Akhir</label
          >
          <input
            id="late-date-to"
            v-model="dateTo"
            type="date"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          />
        </div>
        <div class="flex items-end gap-2">
          <UiButton size="sm" @click="applyFilters">Terapkan</UiButton>
          <UiButton size="sm" outline variant="secondary" @click="resetFilters">Reset</UiButton>
        </div>
      </div>
    </UiCard>

    <!-- Loading -->
    <div v-if="attendanceStore.loading.LateStats" class="space-y-4">
      <div class="grid grid-cols-3 gap-2 sm:gap-4">
        <UiCard v-for="i in 3" :key="i">
          <UiSkeleton class="h-4 w-24 mb-2" />
          <UiSkeleton class="h-8 w-16" />
        </UiCard>
      </div>
      <UiCard v-for="i in 3" :key="i">
        <UiSkeleton class="h-4 w-32 mb-2" />
        <UiSkeleton class="h-3 w-48" />
      </UiCard>
    </div>

    <!-- Stats Cards -->
    <div v-else-if="lateStats" class="space-y-4">
      <div class="grid grid-cols-3 gap-2 sm:gap-4">
        <UiCard
          :padded="false"
          :classes="{ card: 'h-full', body: 'flex h-full flex-col p-3 sm:p-5' }"
        >
          <p class="text-xs text-gray-500">Total Keterlambatan</p>
          <p class="mt-auto pt-1 text-xl font-bold text-gray-900 sm:text-2xl">
            <span class="whitespace-nowrap">{{ lateStats.total_late_days }}</span>
            <span class="block text-xs font-medium text-gray-500 sm:ml-1 sm:inline sm:text-sm">
              hari
            </span>
          </p>
        </UiCard>
        <UiCard
          :padded="false"
          :classes="{ card: 'h-full', body: 'flex h-full flex-col p-3 sm:p-5' }"
        >
          <p class="text-xs text-gray-500">Rata-rata Telat</p>
          <p class="mt-auto pt-1 text-xl font-bold text-gray-900 sm:text-2xl">
            <span class="whitespace-nowrap">{{ Math.round(lateStats.avg_late_minutes) }}</span>
            <span class="block text-xs font-medium text-gray-500 sm:ml-1 sm:inline sm:text-sm">
              menit
            </span>
          </p>
        </UiCard>
        <UiCard
          :padded="false"
          :classes="{ card: 'h-full', body: 'flex h-full flex-col p-3 sm:p-5' }"
        >
          <p class="text-xs text-gray-500">Total Menit Telat</p>
          <p class="mt-auto pt-1 text-xl font-bold text-gray-900 sm:text-2xl">
            <span class="whitespace-nowrap">{{
              lateStats.trend.reduce((sum, t) => sum + t.total_minutes, 0)
            }}</span>
            <span class="block text-xs font-medium text-gray-500 sm:ml-1 sm:inline sm:text-sm">
              menit
            </span>
          </p>
        </UiCard>
      </div>

      <!-- Trend Chart (simple bar chart) -->
      <UiCard v-if="lateStats.trend.length > 0" :padded="false" :classes="{ body: 'p-5' }">
        <h3 class="mb-3 flex items-center gap-2 text-sm font-semibold text-gray-900">
          <PhChartLineUp class="h-4 w-4" />
          Tren Keterlambatan
        </h3>
        <div>
          <div
            v-for="t in lateStats.trend.slice().sort((a, b) => a.date.localeCompare(b.date))"
            :key="t.date"
            class="flex items-center gap-3 py-1"
            :title="`${formatDate(t.date)}: ${t.late_count}x, ${t.total_minutes} menit`"
          >
            <span class="w-20 shrink-0 text-xs whitespace-nowrap text-gray-500">{{
              formatDate(t.date)
            }}</span>
            <div class="h-2 flex-1 overflow-hidden rounded-full bg-gray-100">
              <div
                class="h-full rounded-r-full bg-amber-500 transition-all"
                :style="{
                  width: `${Math.min((t.late_count / Math.max(...lateStats.trend.map((x) => x.late_count))) * 100, 100)}%`,
                }"
              ></div>
            </div>
            <span class="w-8 shrink-0 text-right text-xs font-medium text-gray-900 tabular-nums"
              >{{ t.late_count }}x</span
            >
          </div>
        </div>
      </UiCard>

      <!-- Details Table -->
      <UiTable
        v-if="lateStats.details.length > 0"
        :columns="lateColumns"
        :datas="lateStats.details as any"
      >
        <template #header-late_minutes>
          <div class="flex items-center gap-1">
            <PhWarning class="w-4 h-4 text-yellow-600" />
            Telat
          </div>
        </template>

        <template #date="{ value }">
          <span class="text-sm">{{ formatDate(value as string) }}</span>
        </template>

        <template #user_name="{ value }">
          <span class="font-medium">{{ value }}</span>
        </template>

        <template #shift_name="{ value }">
          <span class="text-sm">{{ value || '-' }}</span>
        </template>

        <template #time_in="{ value }">
          <span class="text-sm">{{ value ? formatTime(value as string) : '-' }}</span>
        </template>

        <template #late_minutes="{ value }">
          <UiBadge color="warning">{{ value }} menit</UiBadge>
        </template>

        <template #office_name="{ value }">
          <span class="text-sm">{{ value || '-' }}</span>
        </template>
      </UiTable>

      <!-- Empty -->
      <UiEmptyState
        v-else
        :icon="PhCalendar"
        title="Tidak ada keterlambatan"
        description="Tidak ada data keterlambatan untuk periode yang dipilih."
      />

      <!-- Pagination -->
      <div v-if="lateStats && lateStats.total_records > pageSize" class="flex justify-center">
        <UiPagination
          :page="currentPage"
          :total-pages="Math.ceil(lateStats.total_records / pageSize)"
          @update:page="handlePageChange"
        />
      </div>
    </div>

    <!-- Empty State -->
    <UiEmptyState
      v-else
      :icon="PhChartLineUp"
      title="Belum ada data"
      description="Statistik keterlambatan akan muncul di sini."
    />
  </div>
</template>
