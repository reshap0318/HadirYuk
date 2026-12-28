<script setup lang="ts">
import { UiModal, UiBadge } from '@/components/utils'
import { ref, computed } from 'vue'
import { useAttendanceStore } from '@/stores/attendance'
import type { IAttendanceHistoryItem, ICorrectionLog, ICorrectionValues } from '@/stores/attendance'
import { getStatusBadge, getStatusOutBadge, getMethodLabel } from '@/helpers/attendance'
import { formatDateForInput } from '@/helpers/date'
import {
  PhCalendar,
  PhClock,
  PhMapPin,
  PhUser,
  PhBriefcase,
  PhTimer,
  PhWarning,
  PhFingerprint,
} from '@phosphor-icons/vue'

const attendanceStore = useAttendanceStore()

const modalVisible = ref(false)
const detail = ref<IAttendanceHistoryItem | null>(null)
const corrections = ref<ICorrectionLog[]>([])
const correctionsLoading = ref(false)
const correctionsError = ref('')

const statusBadge = computed(() => getStatusBadge(detail.value?.status || '-'))
const statusOutBadge = computed(() => getStatusOutBadge(detail.value?.status_out))

// only the record opened last may fill the log
let request = 0

async function show(item: IAttendanceHistoryItem) {
  const current = ++request
  detail.value = item
  modalVisible.value = true
  corrections.value = []
  correctionsError.value = ''
  correctionsLoading.value = !!(item.corrected_at || item.correction_reason)
  if (!correctionsLoading.value) return

  try {
    const list = await attendanceStore.fetchCorrections(item.id)
    if (current === request) corrections.value = list
  } catch (error: any) {
    // without permission for the log, the reason below still tells enough
    if (current === request && error?.response?.status !== 403) {
      correctionsError.value = error?.response?.data?.message || 'Gagal memuat riwayat koreksi.'
    }
  } finally {
    if (current === request) correctionsLoading.value = false
  }
}

function formatDateTime(timeString: string): string {
  return new Date(timeString).toLocaleString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatLogTime(timeString: string | null): string {
  if (!timeString) return '-'
  // a time on another day than the attendance (night shift) needs its date
  return formatDateForInput(timeString) === formatDateForInput(detail.value!.date)
    ? formatTime(timeString)
    : formatDateTime(timeString)
}

function changes({ old, new: next }: ICorrectionLog) {
  const rows: [string, (v: ICorrectionValues) => string][] = [
    ['Check-in', (v) => formatLogTime(v.time_in)],
    ['Check-out', (v) => formatLogTime(v.time_out)],
    ['Status', (v) => getStatusBadge(v.status || '-').label],
    ['Status keluar', (v) => getStatusOutBadge(v.status_out)?.label || '-'],
    ['Durasi', (v) => `${Math.floor(v.duration_minutes / 60)}h ${v.duration_minutes % 60}m`],
    ['Lembur', (v) => `${v.overtime_minutes}m`],
  ]
  return rows
    .map(([label, format]) => ({ label, from: format(old), to: format(next) }))
    .filter((c) => c.from !== c.to)
}

function formatDate(dateString: string): string {
  const date = new Date(dateString)
  return date.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
}

function formatTime(timeString: string): string {
  const date = new Date(timeString)
  return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function formatDistance(meters?: number): string {
  if (!meters) return '-'
  return meters < 1000 ? `${Math.round(meters)}m` : `${(meters / 1000).toFixed(1)}km`
}

defineExpose({ show })
</script>

<template>
  <UiModal v-model="modalVisible" title="Detail Absensi" size="lg">
    <div v-if="detail" class="space-y-4">
      <!-- Status -->
      <div class="flex items-center gap-2">
        <UiBadge :color="statusBadge.color" size="lg">{{ statusBadge.label }}</UiBadge>
        <UiBadge v-if="statusOutBadge" :color="statusOutBadge.color" size="lg">
          {{ statusOutBadge.label }}
        </UiBadge>
        <span v-if="detail.overtime_minutes" class="text-xs text-orange-600">
          (+{{ detail.overtime_minutes }}m lembur)
        </span>
      </div>

      <!-- Main Info -->
      <div class="grid gap-3 sm:grid-cols-2">
        <div class="flex items-center gap-2 text-sm">
          <PhCalendar class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Tanggal:</span>
          <span class="font-medium">{{ formatDate(detail.date) }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhBriefcase class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Shift:</span>
          <span class="font-medium">{{ detail.shift_name || '-' }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhClock class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Check-in:</span>
          <span class="font-medium">{{ detail.time_in ? formatTime(detail.time_in) : '-' }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhClock class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Check-out:</span>
          <span class="font-medium">{{ detail.time_out ? formatTime(detail.time_out) : '-' }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhFingerprint class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Metode:</span>
          <span class="font-medium">
            Masuk {{ getMethodLabel(detail.method_in) }} · Keluar
            {{ getMethodLabel(detail.method_out) }}
          </span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhTimer class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Durasi:</span>
          <span class="font-medium">{{ detail.duration || '-' }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhMapPin class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Kantor:</span>
          <span class="font-medium">{{ detail.office_name || '-' }}</span>
        </div>
        <div v-if="detail.distance_meters" class="flex items-center gap-2 text-sm">
          <PhMapPin class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Jarak:</span>
          <span class="font-medium">{{ formatDistance(detail.distance_meters) }}</span>
        </div>
        <div class="flex items-center gap-2 text-sm">
          <PhUser class="w-4 h-4 text-gray-500" />
          <span class="text-gray-600">Karyawan:</span>
          <span class="font-medium">{{ detail.user_name || '-' }}</span>
        </div>
      </div>

      <!-- Evidence -->
      <div v-if="detail.image_in || detail.image_out" class="mt-4 pt-4 border-t border-gray-100">
        <h4 class="text-sm font-semibold text-gray-900 mb-3">Bukti Absensi</h4>
        <div class="grid gap-4 sm:grid-cols-2">
          <div v-if="detail.image_in" class="space-y-2">
            <span class="text-xs font-medium text-gray-500">Check-in</span>
            <div class="aspect-square rounded-lg overflow-hidden border border-gray-200 bg-gray-50">
              <img
                :src="detail.image_in"
                alt="Bukti Check-in"
                class="w-full h-full object-cover hover:scale-105 transition-transform duration-300"
              />
            </div>
          </div>
          <div v-if="detail.image_out" class="space-y-2">
            <span class="text-xs font-medium text-gray-500">Check-out</span>
            <div class="aspect-square rounded-lg overflow-hidden border border-gray-200 bg-gray-50">
              <img
                :src="detail.image_out"
                alt="Bukti Check-out"
                class="w-full h-full object-cover hover:scale-105 transition-transform duration-300"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Correction Info -->
      <div
        v-if="detail.corrected_at || detail.correction_reason"
        class="mt-4 p-3 bg-yellow-50 border border-yellow-200 rounded-lg"
      >
        <div class="flex items-center gap-2 mb-1">
          <PhWarning class="w-4 h-4 text-yellow-600" />
          <span class="text-sm font-medium text-yellow-800">
            {{ corrections.length ? 'Riwayat Koreksi' : 'Dikoreksi' }}
          </span>
        </div>
        <p v-if="correctionsLoading" role="status" class="text-sm text-yellow-700">
          Memuat riwayat koreksi...
        </p>
        <ul v-else-if="corrections.length" class="divide-y divide-yellow-200">
          <li v-for="log in corrections" :key="log.id" class="py-2 text-sm text-yellow-800">
            <p class="text-xs text-yellow-700">
              <span class="font-medium">{{ log.corrected_by_name || '-' }}</span> ·
              {{ formatDateTime(log.created_at) }}
            </p>
            <p class="break-words">Alasan: {{ log.reason }}</p>
            <p v-for="c in changes(log)" :key="c.label">
              {{ c.label }}: {{ c.from }} → <span class="font-medium">{{ c.to }}</span>
            </p>
          </li>
        </ul>
        <template v-else>
          <p v-if="correctionsError" role="alert" class="text-sm text-red-600 mb-1">
            {{ correctionsError }}
          </p>
          <p class="text-sm text-yellow-700">{{ detail.correction_reason }}</p>
          <p v-if="detail.corrected_at" class="text-xs text-yellow-600 mt-1">
            {{ formatTime(detail.corrected_at) }}
          </p>
        </template>
      </div>
    </div>
  </UiModal>
</template>
