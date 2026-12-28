<script setup lang="ts">
import { UiCard, UiBadge } from '@/components/utils'
import { PhCheckCircle, PhTimer } from '@phosphor-icons/vue'

defineProps<{
  isAllDone: boolean
  activeSession: boolean
  totalDurationToday: string
  activeSessionInfo: {
    shiftName: string
    checkInTime: string
    status: string
  } | null
}>()
</script>

<template>
  <UiCard :padded="false" :classes="{ body: 'p-5' }">
    <!-- All done -->
    <div v-if="isAllDone" class="flex items-center gap-3">
      <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-emerald-50">
        <PhCheckCircle class="h-5 w-5 text-emerald-600" />
      </div>
      <div class="min-w-0 flex-1">
        <p class="text-xs text-gray-500">Absensi Hari Ini</p>
        <p class="text-sm font-medium text-gray-900">Selesai</p>
      </div>
      <div v-if="totalDurationToday !== '-'" class="text-right">
        <p class="text-xs text-gray-500">Total</p>
        <p class="text-sm font-medium whitespace-nowrap text-gray-900">{{ totalDurationToday }}</p>
      </div>
    </div>

    <!-- Active session -->
    <div v-else-if="activeSessionInfo" class="flex items-center gap-3">
      <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-amber-50">
        <PhTimer class="h-5 w-5 text-amber-600" />
      </div>
      <div class="min-w-0 flex-1">
        <p class="text-xs text-gray-500">Sedang Berjalan</p>
        <p class="truncate text-sm font-medium text-gray-900">{{ activeSessionInfo.shiftName }}</p>
        <UiBadge
          class="mt-1"
          :color="activeSessionInfo.status === 'present' ? 'success' : 'warning'"
        >
          {{ activeSessionInfo.status === 'present' ? 'Tepat Waktu' : 'Terlambat' }}
        </UiBadge>
      </div>
      <div class="shrink-0 text-right">
        <p class="text-xs text-gray-500">Check-in</p>
        <p class="text-sm font-medium whitespace-nowrap text-gray-900 tabular-nums">
          {{ activeSessionInfo.checkInTime }}
        </p>
      </div>
    </div>

    <!-- No session yet -->
    <div v-else class="flex items-center gap-3">
      <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-gray-100">
        <div class="h-2.5 w-2.5 rounded-full bg-gray-400"></div>
      </div>
      <div>
        <p class="text-xs text-gray-500">Status</p>
        <p class="text-sm font-medium text-gray-900">Belum Check-in</p>
      </div>
    </div>
  </UiCard>
</template>
