<script setup lang="ts">
import { UiModal, UiBadge } from '@/components/utils'
import { ref, computed } from 'vue'
import { useAttendanceStore } from '@/stores/attendance'
import type { IAttendanceHistoryItem, ICorrectionLog, ICorrectionValues } from '@/stores/attendance'
import { getStatusBadge, getStatusOutBadge, getMethodLabel } from '@/helpers/attendance'
import { isSameDay, formatDayMonth } from '@/helpers/date'

const attendanceStore = useAttendanceStore()

const modalVisible = ref(false)
const detail = ref<IAttendanceHistoryItem | null>(null)
const corrections = ref<ICorrectionLog[]>([])
const correctionsLoading = ref(false)
const correctionsError = ref('')

const statusBadge = computed(() => getStatusBadge(detail.value?.status || '-'))
const statusOutBadge = computed(() => getStatusOutBadge(detail.value?.status_out))

const sides = computed(() => {
  const d = detail.value!
  return [
    { label: 'Check-in', time: d.time_in, method: d.method_in, image: d.image_in },
    { label: 'Check-out', time: d.time_out, method: d.method_out, image: d.image_out },
  ]
})

const facts = computed(() => {
  const d = detail.value!
  return [
    { label: 'Shift', value: d.shift_name || '-' },
    { label: 'Durasi', value: d.duration || '-' },
    { label: 'Lembur', value: d.overtime_minutes ? `${d.overtime_minutes} menit` : '-' },
    { label: 'Kantor', value: d.office_name || '-' },
    { label: 'Jarak check-in', value: formatDistance(d.distance_meters) },
  ]
})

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
  return isSameDay(timeString, detail.value!.date)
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
  return date.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

function formatDistance(meters?: number): string {
  if (!meters) return '-'
  return meters < 1000 ? `${Math.round(meters)}m` : `${(meters / 1000).toFixed(1)}km`
}

defineExpose({ show })
</script>

<template>
  <UiModal v-model="modalVisible" title="Detail Absensi" size="2xl">
    <div v-if="detail" class="space-y-6">
      <!-- Who, when, status -->
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <p class="text-lg font-semibold text-gray-900">{{ detail.user_name || '-' }}</p>
          <p class="mt-0.5 text-sm text-gray-600">{{ formatDate(detail.date) }}</p>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <UiBadge :color="statusBadge.color" size="lg">{{ statusBadge.label }}</UiBadge>
          <UiBadge v-if="statusOutBadge" :color="statusOutBadge.color" size="lg">
            {{ statusOutBadge.label }}
          </UiBadge>
        </div>
      </div>

      <!-- Check-in and check-out, each with its method and photo -->
      <div class="grid grid-cols-2 gap-3 sm:gap-4">
        <div
          v-for="side in sides"
          :key="side.label"
          class="overflow-hidden rounded-xl border border-gray-200"
        >
          <div class="px-4 py-3">
            <p class="text-xs text-gray-500">{{ side.label }}</p>
            <p class="mt-1 text-2xl font-semibold tabular-nums text-gray-900">
              {{ side.time ? formatTime(side.time) : '-' }}
            </p>
            <p class="mt-1 text-sm text-gray-600">
              {{ side.time ? getMethodLabel(side.method) : 'Belum tercatat' }}
              <template v-if="side.time && !isSameDay(side.time, detail.date)">
                · {{ formatDayMonth(side.time) }}
              </template>
            </p>
          </div>
          <a v-if="side.image" :href="side.image" target="_blank" rel="noopener">
            <img
              :src="side.image"
              :alt="`Foto ${side.label}`"
              class="aspect-4/3 w-full border-t border-gray-200 bg-gray-50 object-cover"
            />
          </a>
        </div>
      </div>

      <!-- Other facts -->
      <dl class="grid grid-cols-2 gap-x-4 gap-y-4 sm:grid-cols-3">
        <div v-for="fact in facts" :key="fact.label" class="min-w-0">
          <dt class="text-xs text-gray-500">{{ fact.label }}</dt>
          <dd class="mt-0.5 text-sm font-medium break-words text-gray-900">{{ fact.value }}</dd>
        </div>
      </dl>

      <!-- Corrections -->
      <section v-if="detail.corrected_at || detail.correction_reason">
        <h4 class="mb-3 text-sm font-semibold text-gray-900">
          {{ corrections.length ? 'Riwayat Koreksi' : 'Dikoreksi' }}
        </h4>
        <p v-if="correctionsLoading" role="status" class="text-sm text-gray-500">
          Memuat riwayat koreksi...
        </p>
        <ul v-else-if="corrections.length" class="space-y-3">
          <li
            v-for="log in corrections"
            :key="log.id"
            class="rounded-xl border border-gray-200 px-4 py-3 text-sm text-gray-700"
          >
            <p class="flex flex-wrap justify-between gap-x-4 text-xs text-gray-500">
              <span class="font-medium text-gray-900">{{ log.corrected_by_name || '-' }}</span>
              <span>{{ formatDateTime(log.created_at) }}</span>
            </p>
            <p class="mt-2 break-words">Alasan: {{ log.reason }}</p>
            <div v-if="changes(log).length" class="mt-2 space-y-1 border-t border-gray-100 pt-2">
              <p v-for="c in changes(log)" :key="c.label">
                <span class="text-gray-500">{{ c.label }}:</span> {{ c.from }} →
                <span class="font-medium text-gray-900">{{ c.to }}</span>
              </p>
            </div>
          </li>
        </ul>
        <div v-else class="rounded-xl border border-gray-200 px-4 py-3 text-sm text-gray-700">
          <p v-if="correctionsError" role="alert" class="mb-1 text-red-600">
            {{ correctionsError }}
          </p>
          <p class="break-words">{{ detail.correction_reason }}</p>
          <p v-if="detail.corrected_at" class="mt-1 text-xs text-gray-500">
            {{ formatDateTime(detail.corrected_at) }}
          </p>
        </div>
      </section>
    </div>
  </UiModal>
</template>
