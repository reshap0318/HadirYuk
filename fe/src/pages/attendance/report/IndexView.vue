<script setup lang="ts">
import { UiCard, UiButton, UiPagination, UiEmptyState, UiBadge, UiTable } from '@/components/utils'
import { ref, onMounted, computed } from 'vue'
import { useAttendanceStore } from '@/stores/attendance'
import type { IAttendanceHistoryItem, IHistoryParams } from '@/stores/attendance'
import { useUserStore } from '@/stores/user'
import type { IUser } from '@/stores/user'
import type { TTableColumn } from '@/components/utils/types'
import { PhDownload, PhCalendar, PhPencil, PhEye } from '@phosphor-icons/vue'
import { getStatusBadge, getStatusOutBadge, getMethodLabel } from '@/helpers/attendance'
import { isSameDay, formatDayMonth } from '@/helpers/date'
import FormModal from '@/pages/attendance/correction/FormModal.vue'
import DetailModal from '@/pages/attendance/history/DetailModal.vue'

const attendanceStore = useAttendanceStore()
const userStore = useUserStore()

const correctionModal = ref<InstanceType<typeof FormModal> | null>(null)
const detailModalRef = ref<InstanceType<typeof DetailModal> | null>(null)

const dateFrom = ref('')
const dateTo = ref('')
const statusFilter = ref('')
const userFilter = ref<number | ''>('')
const departmentFilter = ref('')
const users = ref<IUser[]>([])
const departments = ref<string[]>([])
// filters of the list on screen; paging and exports use these, not unapplied or failed ones
const applied = ref<IHistoryParams>({})
const exporting = ref<'xlsx' | 'pdf'>()
const showFilters = ref(true)

const statusOptions = [
  { value: '', label: 'Semua Status' },
  { value: 'present', label: 'Hadir' },
  { value: 'late', label: 'Terlambat' },
  { value: 'absent', label: 'Tidak Hadir' },
]

const currentPage = computed(() => attendanceStore.historyPage)
const totalPages = computed(() =>
  Math.ceil(attendanceStore.historyTotal / attendanceStore.historyPageSize),
)

const columns: TTableColumn[] = [
  { title: 'Tanggal', data: 'date' },
  { title: 'Karyawan', data: 'user_name' },
  { title: 'Shift', data: 'shift_name' },
  { title: 'Check-in', data: 'time_in' },
  { title: 'Check-out', data: 'time_out' },
  { title: 'Durasi', data: 'duration' },
  { title: 'Status', data: 'status', class: 'max-md:col-span-2' },
  { title: 'Aksi', data: 'action', class: 'md:w-px' },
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
  const params = {
    date_from: dateFrom.value || undefined,
    date_to: dateTo.value || undefined,
    status: statusFilter.value || undefined,
    user_id: userFilter.value || undefined,
    department: departmentFilter.value || undefined,
  }
  if (await attendanceStore.fetchReport(params)) applied.value = params
}

function resetFilters() {
  dateFrom.value = ''
  dateTo.value = ''
  statusFilter.value = ''
  userFilter.value = ''
  departmentFilter.value = ''
  applyFilters()
}

function handlePageChange(page: number) {
  attendanceStore.fetchReport({ ...applied.value, page })
}

async function exportFile(format: 'xlsx' | 'pdf') {
  exporting.value = format
  const blob = await attendanceStore.exportReport(applied.value, format)
  exporting.value = undefined
  if (!blob) return

  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `laporan-absensi-${new Date().toLocaleDateString('en-CA')}.${format}`
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

function onCorrectionSuccess() {
  handlePageChange(currentPage.value)
}

onMounted(async () => {
  attendanceStore.fetchReport()
  attendanceStore.fetchDepartments().then((list) => (departments.value = list))
  users.value = await userStore.fetchAllUsers()
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Laporan Absensi</h1>
        <p class="hidden sm:block text-sm text-gray-600 mt-1">
          Laporan kehadiran seluruh karyawan.
        </p>
      </div>
      <div class="flex gap-2">
        <UiButton
          v-permission="['report.export-excel']"
          size="sm"
          outline
          :disabled="attendanceStore.history.length === 0 || attendanceStore.loading.Export"
          @click="exportFile('xlsx')"
        >
          <template #icon>
            <PhDownload class="w-4 h-4" />
          </template>
          {{ exporting === 'xlsx' ? 'Mengekspor...' : 'Excel' }}
        </UiButton>
        <UiButton
          v-permission="['report.export-pdf']"
          size="sm"
          outline
          :disabled="attendanceStore.history.length === 0 || attendanceStore.loading.Export"
          @click="exportFile('pdf')"
        >
          <template #icon>
            <PhDownload class="w-4 h-4" />
          </template>
          {{ exporting === 'pdf' ? 'Mengekspor...' : 'PDF' }}
        </UiButton>
      </div>
    </div>

    <!-- Filters -->
    <UiCard v-if="showFilters" class="mb-6">
      <div class="grid grid-cols-2 gap-4 lg:grid-cols-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Tanggal Mulai</label>
          <input
            v-model="dateFrom"
            type="date"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Tanggal Akhir</label>
          <input
            v-model="dateTo"
            type="date"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Karyawan</label>
          <select
            v-model="userFilter"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          >
            <option value="">Semua Karyawan</option>
            <option v-for="user in users" :key="user.id" :value="user.id">
              {{ user.name }}
            </option>
          </select>
        </div>
        <div>
          <label for="filter-department" class="block text-sm font-medium text-gray-700 mb-1">
            Departemen
          </label>
          <select
            id="filter-department"
            v-model="departmentFilter"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          >
            <option value="">Semua Departemen</option>
            <option v-for="name in departments" :key="name" :value="name">{{ name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Status</label>
          <select
            v-model="statusFilter"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm"
          >
            <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>
        </div>
        <div class="flex items-end gap-2">
          <UiButton size="sm" @click="applyFilters">Terapkan</UiButton>
          <UiButton size="sm" outline variant="secondary" @click="resetFilters">Reset</UiButton>
        </div>
      </div>
    </UiCard>

    <!-- Table -->
    <UiTable
      :columns="columns"
      :datas="attendanceStore.history"
      :is-loading="attendanceStore.loading.Report"
    >
      <template #date="{ value }">
        <span>{{ formatDate(value as string) }}</span>
      </template>

      <template #user_name="{ value }">
        <span class="font-medium">{{ value }}</span>
      </template>

      <template #shift_name="{ value }">
        <span>{{ value || '-' }}</span>
      </template>

      <template #time_in="{ value, item }">
        <template v-if="value">
          <div class="font-medium tabular-nums">{{ formatTime(value as string) }}</div>
          <div class="text-xs text-gray-500">
            {{ getMethodLabel(item.method_in as string | undefined) }}
          </div>
        </template>
        <span v-else class="text-gray-400">-</span>
      </template>

      <template #time_out="{ value, item }">
        <template v-if="value">
          <div class="font-medium tabular-nums">
            {{ formatTime(value as string) }}
            <span
              v-if="!isSameDay(value as string, item.date as string)"
              class="text-xs font-normal text-gray-500"
            >
              ({{ formatDayMonth(value as string) }})
            </span>
          </div>
          <div class="text-xs text-gray-500">
            {{ getMethodLabel(item.method_out as string | undefined) }}
          </div>
        </template>
        <span v-else class="text-gray-400">-</span>
      </template>

      <template #duration="{ value }">
        <span>{{ value || '-' }}</span>
      </template>

      <template #status="{ value, item }">
        <div class="flex flex-wrap items-center gap-1.5">
          <UiBadge :color="getStatusBadge(value as string).color">
            {{ getStatusBadge(value as string).label }}
          </UiBadge>
          <UiBadge
            v-if="getStatusOutBadge(item.status_out as string | undefined)"
            :color="getStatusOutBadge(item.status_out as string | undefined)!.color"
          >
            {{ getStatusOutBadge(item.status_out as string | undefined)!.label }}
          </UiBadge>
          <UiBadge
            v-if="item.correction_reason"
            color="neutral"
            :title="'Alasan: ' + item.correction_reason"
          >
            Dikoreksi
          </UiBadge>
        </div>
      </template>

      <template #action="{ item }">
        <div class="flex items-center gap-2">
          <UiButton
            size="sm"
            outline
            variant="secondary"
            title="Lihat Detail"
            aria-label="Lihat Detail"
            @click="detailModalRef?.show(item as unknown as IAttendanceHistoryItem)"
          >
            <template #icon>
              <PhEye class="h-4 w-4" />
            </template>
          </UiButton>
          <UiButton
            v-permission="['attendance.correct']"
            size="sm"
            outline
            variant="secondary"
            title="Koreksi Absensi"
            aria-label="Koreksi Absensi"
            @click="correctionModal?.show(item as unknown as IAttendanceHistoryItem)"
          >
            <template #icon>
              <PhPencil class="h-4 w-4" />
            </template>
          </UiButton>
        </div>
      </template>

      <template #empty>
        <div>
          <UiEmptyState
            variant="compact"
            :icon="PhCalendar"
            title="Tidak ada data"
            description="Tidak ada data absensi untuk filter yang dipilih."
          />
        </div>
      </template>
    </UiTable>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="mt-6 flex justify-center">
      <UiPagination :page="currentPage" :total-pages="totalPages" @update:page="handlePageChange" />
    </div>

    <!-- Correction Modal -->
    <FormModal ref="correctionModal" @success="onCorrectionSuccess" />

    <!-- Detail Modal -->
    <DetailModal ref="detailModalRef" />
  </div>
</template>
