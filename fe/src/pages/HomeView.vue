<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useDashboardStore } from '@/stores/dashboard'
import { UiCard, UiButton, UiSkeleton, UiBadge } from '@/components/utils'
import {
  PhClock,
  PhSignIn,
  PhSignOut,
  PhCheckCircle,
  PhCalendar,
  PhUsers,
  PhXCircle,
  PhClockCountdown,
} from '@phosphor-icons/vue'

const router = useRouter()
const dashboardStore = useDashboardStore()

const dash = computed(() => dashboardStore.employeeDashboard)
const loading = computed(() => dashboardStore.loading.employee)

const quickLinks = [
  { label: 'Absensi', to: '/attendance', icon: PhSignIn, color: 'bg-blue-100 text-blue-600' },
  {
    label: 'Riwayat',
    to: '/attendance/history',
    icon: PhClock,
    color: 'bg-emerald-100 text-emerald-600',
  },
  { label: 'Profil', to: '/profile', icon: PhUsers, color: 'bg-purple-100 text-purple-600' },
]

function toDate(date: string): Date {
  return new Date(date + 'T00:00:00')
}

const now = ref(new Date())
let timer: ReturnType<typeof setInterval> | null = null

const actionConfig = computed(() => {
  const action = dash.value?.today_status?.current_action
  if (!action) return null
  switch (action.action) {
    case 'checkin':
      return {
        label: 'Siap Check-in',
        sub: action.shift
          ? `${action.shift.name} (${action.shift.start_time} - ${action.shift.end_time})`
          : '',
        btn: 'Check-in',
        bg: 'bg-blue-50 text-blue-700',
        iconBg: 'bg-blue-100 text-blue-600',
        icon: PhSignIn,
      }
    case 'checkout':
      return {
        label: 'Siap Check-out',
        sub: action.shift
          ? `${action.shift.name} (${action.shift.start_time} - ${action.shift.end_time})`
          : '',
        btn: 'Check-out',
        bg: 'bg-amber-50 border-amber-200 text-amber-700',
        iconBg: 'bg-amber-100 text-amber-600',
        icon: PhSignOut,
      }
    case 'done':
      return {
        label:
          dash.value?.today_status?.todays_shifts?.length ||
          dash.value?.today_status?.sessions?.length
            ? 'Semua Selesai'
            : 'Tidak Ada Shift Hari Ini',
        sub: '',
        btn: 'Lihat',
        bg: 'bg-emerald-50 border-emerald-200 text-emerald-700',
        iconBg: 'bg-emerald-100 text-emerald-600',
        icon: PhCheckCircle,
      }
    default:
      return null
  }
})

const statsConfig = computed(() => [
  {
    label: 'Hadir',
    value: dash.value?.monthly_stats?.total_present || 0,
    color: 'text-emerald-600',
    bg: 'bg-emerald-100',
    icon: PhCheckCircle,
  },
  {
    label: 'Terlambat',
    value: dash.value?.monthly_stats?.total_late || 0,
    color: 'text-amber-600',
    bg: 'bg-amber-100',
    icon: PhClock,
  },
  {
    label: 'Tidak Hadir',
    value: dash.value?.monthly_stats?.total_absent || 0,
    color: 'text-red-600',
    bg: 'bg-red-100',
    icon: PhXCircle,
  },
  {
    label: 'Lembur',
    value: dash.value?.monthly_stats?.total_overtime || 0,
    suffix: 'menit',
    color: 'text-purple-600',
    bg: 'bg-purple-100',
    icon: PhClockCountdown,
  },
])

onMounted(async () => {
  await dashboardStore.fetchEmployeeDashboard()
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

function goToAttendance() {
  router.push('/attendance')
}

function formatTime(dateStr?: string): string {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}
</script>

<template>
  <div class="mx-auto md:mx-4">
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Dashboard</h1>
        <p class="mt-1 hidden text-sm text-gray-600 sm:block">Ringkasan aktivitas absensi Anda.</p>
      </div>
      <div class="shrink-0 text-right">
        <p class="text-2xl font-bold text-gray-900 tabular-nums">
          {{ now.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }) }}
        </p>
        <p class="text-xs text-gray-500">
          {{ now.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'short' }) }}
        </p>
      </div>
    </div>

    <div v-if="loading" class="space-y-4">
      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <UiSkeleton v-for="i in 4" :key="i" variant="rect" height="h-24" rounded />
      </div>
      <div class="grid gap-4 lg:grid-cols-2">
        <UiSkeleton variant="rect" height="h-40" rounded />
        <UiSkeleton variant="rect" height="h-40" rounded />
      </div>
    </div>

    <div v-else-if="dash" class="space-y-4">
      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <UiCard
          v-for="stat in statsConfig"
          :key="stat.label"
          :padded="false"
          :classes="{ body: 'p-5' }"
        >
          <div class="flex items-center gap-2">
            <div
              class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg"
              :class="[stat.bg, stat.color]"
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
        </UiCard>
      </div>

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <!-- Daily Status -->
        <UiCard :padded="false" :classes="{ card: 'h-full', body: 'flex h-full flex-col p-5' }">
          <h2 class="mb-4 text-sm font-semibold text-gray-900">Status Harian</h2>
          <div class="mb-4 flex items-center gap-3">
            <div
              v-if="actionConfig"
              class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl"
              :class="actionConfig.bg"
            >
              <component :is="actionConfig.icon" class="h-6 w-6" />
            </div>
            <div class="min-w-0">
              <p class="text-sm font-semibold text-gray-900">
                {{ actionConfig?.label || 'Belum ada aktivitas' }}
              </p>
              <p v-if="actionConfig?.sub" class="text-xs text-gray-500">{{ actionConfig.sub }}</p>
            </div>
          </div>
          <UiButton full-width size="sm" class="mt-auto py-2.5" @click="goToAttendance">
            <template #icon>
              <PhClock class="h-4 w-4" />
            </template>
            Buka Absensi
          </UiButton>
        </UiCard>

        <!-- Shift Today Detail -->
        <UiCard :padded="false" :classes="{ card: 'h-full', body: 'p-5' }">
          <div class="mb-4 flex items-center justify-between">
            <h2 class="text-sm font-semibold text-gray-900">Detail Shift Hari Ini</h2>
            <PhCalendar class="h-4 w-4 text-gray-400" />
          </div>
          <div class="space-y-3">
            <!-- Current Shift -->
            <button
              v-if="dash.today_status?.current_action?.shift"
              type="button"
              class="flex w-full items-center justify-between gap-3 rounded-lg bg-blue-50 p-3 text-left transition-colors hover:bg-blue-100"
              @click="goToAttendance"
            >
              <span class="min-w-0">
                <span class="block text-xs text-gray-500">Shift Saat Ini</span>
                <span class="block text-sm font-medium text-gray-900">
                  {{ dash.today_status.current_action.shift.name }}
                </span>
              </span>
              <span class="text-sm font-medium whitespace-nowrap text-gray-900 tabular-nums">
                {{ dash.today_status.current_action.shift.start_time }} -
                {{ dash.today_status.current_action.shift.end_time }}
              </span>
            </button>

            <!-- Today's Sessions -->
            <div v-if="dash.today_status?.sessions?.length">
              <p class="mb-1.5 text-xs text-gray-500">Sesi Hari Ini</p>
              <div class="space-y-1.5">
                <div
                  v-for="session in dash.today_status.sessions"
                  :key="session.id"
                  class="flex items-center gap-2 text-sm"
                >
                  <span
                    class="h-2 w-2 shrink-0 rounded-full"
                    :class="session.status === 'present' ? 'bg-emerald-500' : 'bg-amber-500'"
                  />
                  <span class="font-medium text-gray-900">{{ session.shift_name }}</span>
                  <span class="ml-auto whitespace-nowrap text-gray-500 tabular-nums">{{
                    session.time_in ? formatTime(session.time_in) : '-'
                  }}</span>
                </div>
              </div>
            </div>

            <!-- Today's Shifts (no sessions) -->
            <div v-else-if="dash.today_status?.todays_shifts?.length">
              <p class="mb-1.5 text-xs text-gray-500">Jadwal Shift Hari Ini</p>
              <div class="flex flex-wrap gap-1.5">
                <UiBadge v-for="shift in dash.today_status.todays_shifts" :key="shift.id">
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :style="{ backgroundColor: shift.color_code }"
                  />
                  {{ shift.name }}
                </UiBadge>
              </div>
            </div>

            <!-- No activity -->
            <p v-else class="py-4 text-center text-xs text-gray-500">Belum ada aktivitas</p>
          </div>
        </UiCard>
      </div>

      <!-- Quick Actions -->
      <div class="grid grid-cols-3 gap-4">
        <button
          v-for="link in quickLinks"
          :key="link.to"
          type="button"
          class="flex flex-col items-center gap-2 rounded-xl border border-gray-200 bg-white p-3 shadow-sm transition-colors hover:border-blue-200 hover:bg-blue-50 sm:flex-row sm:justify-center sm:gap-3"
          @click="router.push(link.to)"
        >
          <span class="flex h-9 w-9 items-center justify-center rounded-lg" :class="link.color">
            <component :is="link.icon" class="h-5 w-5" />
          </span>
          <span class="text-sm font-medium text-gray-900">{{ link.label }}</span>
        </button>
      </div>

      <!-- Upcoming Schedule -->
      <div>
        <h2 class="mb-2 text-sm font-semibold text-gray-900">Jadwal Mendatang</h2>
        <div
          v-if="dash.upcoming_shifts?.length"
          class="grid grid-cols-1 gap-2 sm:grid-cols-4 sm:gap-4 xl:grid-cols-7"
        >
          <UiCard
            v-for="shift in dash.upcoming_shifts.slice(0, 7)"
            :key="shift.date + shift.shift_id"
            :padded="false"
            :classes="{ body: 'flex items-center gap-3 p-3 sm:flex-col sm:gap-2 sm:text-center' }"
          >
            <p class="w-16 shrink-0 sm:w-auto">
              <span class="block text-lg font-bold text-gray-900">
                {{ toDate(shift.date).getDate() }}
              </span>
              <span class="block text-xs text-gray-500">
                {{ toDate(shift.date).toLocaleDateString('id-ID', { month: 'short' }) }}
              </span>
            </p>
            <p class="text-sm font-medium whitespace-nowrap text-gray-900 tabular-nums sm:text-xs">
              {{ shift.start_time }}–{{ shift.end_time }}
            </p>
            <UiBadge class="ml-auto max-w-full sm:ml-0">{{ shift.shift_name }}</UiBadge>
          </UiCard>
        </div>
        <UiCard v-else>
          <p class="text-center text-sm text-gray-500">Tidak ada jadwal mendatang</p>
        </UiCard>
      </div>
    </div>

    <UiCard v-else>
      <div class="py-12 text-center">
        <PhUsers class="mx-auto mb-3 h-10 w-10 text-gray-300" />
        <h3 class="text-sm font-semibold text-gray-700">Data Tidak Tersedia</h3>
        <p class="mt-1 mb-3 text-xs text-gray-500">Gagal memuat data dashboard.</p>
        <UiButton size="sm" @click="dashboardStore.fetchEmployeeDashboard()">Muat Ulang</UiButton>
      </div>
    </UiCard>
  </div>
</template>
