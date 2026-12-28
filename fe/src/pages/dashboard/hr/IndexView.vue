<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import { UiButton, UiSkeleton, UiEmptyState, UiCard, UiBadge } from '@/components/utils'
import {
  PhUsers,
  PhSignIn,
  PhSignOut,
  PhClock,
  PhCheckCircle,
  PhXCircle,
  PhClockCountdown,
  PhQuestion,
} from '@phosphor-icons/vue'

const dashboardStore = useDashboardStore()
const hr = computed(() => dashboardStore.hrDashboard)
const loading = computed(() => dashboardStore.loading.hr)

const now = ref(new Date())
let timer: ReturnType<typeof setInterval> | null = null

const attendanceTotal = computed(() => {
  if (!hr.value) return 0
  return (hr.value.present || 0) + (hr.value.late || 0) + (hr.value.absent || 0)
})

function pct(value: number): string {
  if (!attendanceTotal.value) return '0%'
  return Math.round((value / attendanceTotal.value) * 100) + '%'
}

const stats = computed(() => [
  {
    label: 'Hadir',
    value: hr.value?.present || 0,
    note: pct(hr.value?.present || 0) + ' dari total',
    icon: PhCheckCircle,
    color: 'bg-emerald-100 text-emerald-600',
  },
  {
    label: 'Terlambat',
    value: hr.value?.late || 0,
    note: pct(hr.value?.late || 0) + ' dari total',
    icon: PhClock,
    color: 'bg-amber-100 text-amber-600',
  },
  {
    label: 'Tidak Hadir',
    value: hr.value?.absent || 0,
    note: pct(hr.value?.absent || 0) + ' dari total',
    icon: PhXCircle,
    color: 'bg-red-100 text-red-600',
  },
  {
    label: 'Total Karyawan',
    value: hr.value?.total_employees || 0,
    icon: PhUsers,
    color: 'bg-blue-100 text-blue-600',
  },
  {
    label: 'Belum Check-in',
    value: hr.value?.not_yet_check_in || 0,
    icon: PhQuestion,
    color: 'bg-gray-100 text-gray-500',
  },
  {
    label: 'Total Lembur',
    value: hr.value?.total_overtime || 0,
    suffix: 'menit',
    icon: PhClockCountdown,
    color: 'bg-purple-100 text-purple-600',
  },
])

const formattedDate = computed(() => {
  if (!hr.value?.date) return ''
  return new Date(hr.value.date.slice(0, 10) + 'T00:00:00').toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
})

// bar segments, in fixed status order
function segments(dept: { present: number; late: number; absent: number }) {
  return [
    { value: dept.present, class: 'bg-emerald-500' },
    { value: dept.late, class: 'bg-amber-500' },
    { value: dept.absent, class: 'bg-red-500' },
  ].filter((s) => s.value > 0)
}

function relativeTime(dateStr: string): string {
  const diff = Math.floor((Date.now() - new Date(dateStr).getTime()) / 1000)
  if (diff < 60) return 'Baru saja'
  if (diff < 3600) return Math.floor(diff / 60) + ' menit lalu'
  if (diff < 86400) return Math.floor(diff / 3600) + ' jam lalu'
  return Math.floor(diff / 86400) + ' hari lalu'
}

onMounted(() => {
  dashboardStore.fetchHRDashboard()
  timer = setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onUnmounted(() => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
})

function getInitials(name: string): string {
  if (!name) return '?'
  const parts = name.split(' ').filter(Boolean)
  if (parts.length === 1) return parts[0][0]?.toUpperCase() || '?'
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
}

function avatarColor(name: string): string {
  const colors = [
    'bg-blue-100 text-blue-700',
    'bg-emerald-100 text-emerald-700',
    'bg-amber-100 text-amber-700',
    'bg-purple-100 text-purple-700',
    'bg-rose-100 text-rose-700',
    'bg-cyan-100 text-cyan-700',
  ]
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash)
  }
  return colors[Math.abs(hash) % colors.length]
}
</script>

<template>
  <div class="mx-auto md:mx-4">
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Dashboard HR</h1>
        <p v-if="hr" class="mt-1 text-sm text-gray-600">{{ formattedDate }}</p>
      </div>
      <div class="shrink-0 text-right">
        <p class="text-2xl font-bold text-gray-900 tabular-nums">
          {{ now.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }) }}
        </p>
        <p class="text-xs text-gray-500">WIB</p>
      </div>
    </div>

    <div v-if="loading">
      <div class="mb-4 grid grid-cols-2 gap-4 lg:grid-cols-3">
        <UiSkeleton v-for="i in 6" :key="i" variant="rect" height="h-28" rounded />
      </div>
      <div class="grid gap-4 lg:grid-cols-2">
        <UiSkeleton variant="rect" height="h-96" rounded />
        <UiSkeleton variant="rect" height="h-96" rounded />
      </div>
    </div>

    <template v-else-if="hr">
      <div class="mb-4 grid grid-cols-2 gap-4 lg:grid-cols-3">
        <UiCard
          v-for="stat in stats"
          :key="stat.label"
          :padded="false"
          :classes="{ card: 'h-full', body: 'p-5' }"
        >
          <div class="flex items-center gap-2">
            <div
              class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg"
              :class="stat.color"
            >
              <component :is="stat.icon" class="h-4 w-4" />
            </div>
            <p class="text-xs text-gray-500">{{ stat.label }}</p>
          </div>
          <p class="mt-2 text-2xl font-bold whitespace-nowrap text-gray-900">
            {{ stat.value }}
            <span v-if="stat.suffix" class="text-sm font-medium text-gray-500">{{
              stat.suffix
            }}</span>
          </p>
          <p v-if="stat.note" class="text-xs text-gray-500">{{ stat.note }}</p>
        </UiCard>
      </div>

      <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
        <!-- Department Stats -->
        <UiCard :padded="false">
          <h2 class="border-b border-gray-100 p-5 text-sm font-semibold text-gray-900">
            Statistik per Departemen
          </h2>

          <div v-if="hr.department_stats?.length" class="divide-y divide-gray-100">
            <div v-for="dept in hr.department_stats" :key="dept.department" class="p-5">
              <div class="flex items-baseline justify-between gap-3">
                <h3 class="min-w-0 truncate text-sm font-medium text-gray-900">
                  {{ dept.department }}
                </h3>
                <p class="text-xs whitespace-nowrap text-gray-500">
                  {{ dept.total_employees }} Karyawan
                </p>
              </div>
              <div class="my-2 flex h-2 gap-0.5 overflow-hidden rounded-full bg-gray-100">
                <div
                  v-for="seg in segments(dept)"
                  :key="seg.class"
                  :class="seg.class"
                  :style="{ flex: `${seg.value} 1 0%` }"
                />
              </div>
              <div class="flex flex-wrap gap-1.5">
                <UiBadge color="success">{{ dept.present }} Hadir</UiBadge>
                <UiBadge v-if="dept.late" color="warning">{{ dept.late }} Terlambat</UiBadge>
                <UiBadge v-if="dept.absent" color="danger">{{ dept.absent }} Tidak Hadir</UiBadge>
              </div>
            </div>
          </div>

          <p v-else class="p-8 text-center text-sm text-gray-500">Belum ada data departemen</p>
        </UiCard>

        <!-- Recent Activity -->
        <UiCard :padded="false">
          <div class="flex items-center justify-between border-b border-gray-100 p-5">
            <h2 class="text-sm font-semibold text-gray-900">Aktivitas Terbaru</h2>
            <div class="flex items-center gap-2">
              <span class="h-2 w-2 animate-pulse rounded-full bg-emerald-500" />
              <span class="text-xs text-gray-500">Live</span>
            </div>
          </div>

          <div v-if="hr.recent_activity?.length" class="divide-y divide-gray-100">
            <div
              v-for="activity in hr.recent_activity"
              :key="activity.id + activity.action"
              class="flex items-center gap-3 px-5 py-3"
            >
              <div class="relative shrink-0">
                <img
                  v-if="activity.avatar"
                  :src="activity.avatar"
                  :alt="activity.user_name"
                  class="h-9 w-9 rounded-full object-cover"
                />
                <div
                  v-else
                  class="flex h-9 w-9 items-center justify-center rounded-full text-xs font-bold"
                  :class="avatarColor(activity.user_name)"
                >
                  {{ getInitials(activity.user_name) }}
                </div>
                <div
                  class="absolute -right-0.5 -bottom-0.5 flex h-4 w-4 items-center justify-center rounded-full ring-2 ring-white"
                  :class="activity.action === 'checkin' ? 'bg-emerald-500' : 'bg-blue-500'"
                >
                  <PhSignIn v-if="activity.action === 'checkin'" class="h-2.5 w-2.5 text-white" />
                  <PhSignOut v-else class="h-2.5 w-2.5 text-white" />
                </div>
              </div>
              <div class="min-w-0 flex-1">
                <p class="text-sm text-gray-900">
                  <span class="font-semibold">{{ activity.user_name }}</span>
                  {{ activity.action === 'checkin' ? 'check-in' : 'check-out' }}
                </p>
                <p class="text-xs text-gray-500">
                  {{ activity.shift_name }} &middot; {{ relativeTime(activity.time) }}
                </p>
              </div>
            </div>
          </div>

          <p v-else class="p-8 text-center text-sm text-gray-500">Belum ada aktivitas hari ini</p>
        </UiCard>
      </div>
    </template>

    <UiEmptyState
      v-else
      :icon="PhUsers"
      title="Data Tidak Tersedia"
      description="Gagal memuat data dashboard HR."
    >
      <UiButton size="sm" @click="dashboardStore.fetchHRDashboard()">Muat Ulang</UiButton>
    </UiEmptyState>
  </div>
</template>
