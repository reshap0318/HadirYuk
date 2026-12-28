<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import { UiCard, UiSkeleton, UiBadge } from '@/components/utils'
import { PhCaretLeft, PhCaretRight, PhUsers } from '@phosphor-icons/vue'
import type { IScheduleEmployee } from '@/stores/dashboard'

const dashboardStore = useDashboardStore()
const schedule = computed(() => dashboardStore.schedule)
const loading = computed(() => dashboardStore.loading.schedule)

const currentMonth = ref(new Date().getMonth())
const currentYear = ref(new Date().getFullYear())
const selectedDate = ref<string | null>(null)

const monthNames = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
]

const dayNames = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab']

onMounted(() => {
  loadMonth()
})

function loadMonth() {
  const firstDay = new Date(currentYear.value, currentMonth.value, 1)
  const lastDay = new Date(currentYear.value, currentMonth.value + 1, 0)
  const dateFrom = formatDate(firstDay)
  const dateTo = formatDate(lastDay)
  selectedDate.value = null
  dashboardStore.fetchSchedule(dateFrom, dateTo)
}

function prevMonth() {
  if (currentMonth.value === 0) {
    currentMonth.value = 11
    currentYear.value--
  } else {
    currentMonth.value--
  }
  loadMonth()
}

function nextMonth() {
  if (currentMonth.value === 11) {
    currentMonth.value = 0
    currentYear.value++
  } else {
    currentMonth.value++
  }
  loadMonth()
}

function formatDate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function getCalendarDays(): {
  date: Date
  dateStr: string
  isToday: boolean
  isCurrentMonth: boolean
}[] {
  const firstDay = new Date(currentYear.value, currentMonth.value, 1)
  const lastDay = new Date(currentYear.value, currentMonth.value + 1, 0)
  const startPad = firstDay.getDay() // 0=Sun, 1=Mon...

  const days: { date: Date; dateStr: string; isToday: boolean; isCurrentMonth: boolean }[] = []
  const today = new Date()
  const todayStr = formatDate(today)

  // Previous month padding
  const prevMonthLastDay = new Date(currentYear.value, currentMonth.value, 0).getDate()
  for (let i = startPad - 1; i >= 0; i--) {
    const d = new Date(currentYear.value, currentMonth.value - 1, prevMonthLastDay - i)
    days.push({
      date: d,
      dateStr: formatDate(d),
      isToday: formatDate(d) === todayStr,
      isCurrentMonth: false,
    })
  }

  // Current month
  for (let i = 1; i <= lastDay.getDate(); i++) {
    const d = new Date(currentYear.value, currentMonth.value, i)
    days.push({
      date: d,
      dateStr: formatDate(d),
      isToday: formatDate(d) === todayStr,
      isCurrentMonth: true,
    })
  }

  // Next month padding (fill to 42 cells = 6 weeks)
  const remaining = 42 - days.length
  for (let i = 1; i <= remaining; i++) {
    const d = new Date(currentYear.value, currentMonth.value + 1, i)
    days.push({
      date: d,
      dateStr: formatDate(d),
      isToday: formatDate(d) === todayStr,
      isCurrentMonth: false,
    })
  }

  return days
}

const calendarDays = computed(getCalendarDays)

function getShiftsForDate(employee: IScheduleEmployee, dateStr: string) {
  return employee.shifts.filter((s) => s.date === dateStr)
}

function getEmployeesForDate(
  dateStr: string,
): { user: IScheduleEmployee; shifts: IScheduleEmployee['shifts'] }[] {
  return schedule.value
    .filter((emp) => emp.shifts.some((s) => s.date === dateStr))
    .map((emp) => ({
      user: emp,
      shifts: getShiftsForDate(emp, dateStr),
    }))
    .filter((item) => item.shifts.length > 0)
}

function selectDate(dateStr: string) {
  selectedDate.value = selectedDate.value === dateStr ? null : dateStr
}

const selectedDateEmployees = computed(() => {
  if (!selectedDate.value) return []
  return getEmployeesForDate(selectedDate.value)
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header -->
    <div class="mb-6">
      <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Jadwal Shift</h1>
      <p class="mt-1 hidden text-sm text-gray-600 sm:block">
        Kalender jadwal shift seluruh karyawan.
      </p>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="space-y-4">
      <UiSkeleton variant="rect" width="w-full" height="h-16" rounded />
      <UiSkeleton variant="rect" width="w-full" height="h-96" rounded />
    </div>

    <template v-else>
      <UiCard :padded="false" :classes="{ wrapper: 'mb-4' }">
        <!-- Calendar Navigation -->
        <div class="flex items-center justify-between border-b border-gray-100 p-2">
          <button
            type="button"
            class="rounded-lg p-2 text-gray-600 transition-colors hover:bg-gray-100"
            aria-label="Bulan sebelumnya"
            @click="prevMonth"
          >
            <PhCaretLeft class="h-5 w-5" />
          </button>
          <h2 class="text-base font-semibold text-gray-900">
            {{ monthNames[currentMonth] }} {{ currentYear }}
          </h2>
          <button
            type="button"
            class="rounded-lg p-2 text-gray-600 transition-colors hover:bg-gray-100"
            aria-label="Bulan berikutnya"
            @click="nextMonth"
          >
            <PhCaretRight class="h-5 w-5" />
          </button>
        </div>

        <!-- Day Names -->
        <div class="grid grid-cols-7 border-b border-gray-100">
          <div
            v-for="day in dayNames"
            :key="day"
            class="py-2 text-center text-xs font-semibold text-gray-500"
          >
            {{ day }}
          </div>
        </div>

        <!-- Days -->
        <div class="grid grid-cols-7">
          <div
            v-for="(day, idx) in calendarDays"
            :key="idx"
            class="relative min-h-24 min-w-0 cursor-pointer border-r border-b border-gray-100 p-1 transition-colors hover:bg-blue-50/50 sm:p-1.5"
            :class="{
              'bg-gray-50/50': !day.isCurrentMonth,
              'bg-blue-50': day.dateStr === selectedDate,
              'ring-2 ring-blue-500 ring-inset': day.isToday,
            }"
            @click="selectDate(day.dateStr)"
          >
            <span
              class="text-xs font-medium"
              :class="{
                'text-gray-400': !day.isCurrentMonth,
                'text-gray-900': day.isCurrentMonth && !day.isToday,
              }"
            >
              {{ day.date.getDate() }}
            </span>

            <!-- Shift indicators -->
            <div class="mt-1 space-y-1">
              <div
                v-for="emp in getEmployeesForDate(day.dateStr).slice(0, 3)"
                :key="emp.user.user_id"
                class="truncate rounded px-1 py-0.5 text-xs leading-4 font-medium text-white sm:px-1.5"
                :style="{ backgroundColor: emp.shifts[0]?.color_code || '#3B82F6' }"
              >
                {{ emp.user.user_name.split(' ')[0] }}
              </div>
              <div
                v-if="getEmployeesForDate(day.dateStr).length > 3"
                class="px-1 text-xs font-medium whitespace-nowrap text-gray-500"
              >
                +{{ getEmployeesForDate(day.dateStr).length - 3
                }}<span class="hidden sm:inline"> lainnya</span>
              </div>
            </div>
          </div>
        </div>
      </UiCard>

      <!-- Selected Date Detail -->
      <div v-if="selectedDate" class="mb-6">
        <UiCard :padded="false" :classes="{ body: 'p-5' }">
          <h3 class="text-sm font-semibold text-gray-900">Detail Jadwal</h3>
          <p class="mb-3 text-xs text-gray-500">
            {{
              new Date(selectedDate + 'T00:00:00').toLocaleDateString('id-ID', {
                weekday: 'long',
                day: 'numeric',
                month: 'long',
                year: 'numeric',
              })
            }}
          </p>

          <div v-if="selectedDateEmployees.length > 0" class="divide-y divide-gray-100">
            <div
              v-for="item in selectedDateEmployees"
              :key="item.user.user_id"
              class="flex items-start gap-3 py-3"
            >
              <img
                v-if="item.user.avatar"
                :src="item.user.avatar"
                :alt="item.user.user_name"
                class="h-8 w-8 shrink-0 rounded-full object-cover"
              />
              <div
                v-else
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-gray-200 text-xs font-bold text-gray-600"
              >
                {{ item.user.user_name ? item.user.user_name.charAt(0).toUpperCase() : '?' }}
              </div>
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-gray-900">{{ item.user.user_name }}</p>
                <div class="mt-1 flex flex-wrap gap-1.5">
                  <UiBadge v-for="shift in item.shifts" :key="shift.shift_id">
                    <span
                      class="h-1.5 w-1.5 rounded-full"
                      :style="{ backgroundColor: shift.color_code }"
                    />
                    {{ shift.shift_name }} ({{ shift.start_time }} - {{ shift.end_time }})
                  </UiBadge>
                </div>
              </div>
            </div>
          </div>

          <div v-else class="py-8 text-center">
            <PhUsers class="mx-auto mb-2 h-10 w-10 text-gray-300" />
            <p class="text-sm text-gray-500">Tidak ada jadwal shift pada tanggal ini</p>
          </div>
        </UiCard>
      </div>
    </template>
  </div>
</template>
