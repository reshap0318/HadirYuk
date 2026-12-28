<script setup lang="ts">
import { UiCard, UiButton, UiBadge } from '@/components/utils'
import { PhBuildingOffice, PhNavigationArrow } from '@phosphor-icons/vue'

defineProps<{
  nearestOffice: { name: string; radius_meters: number } | null
  distanceText: string
  isInsideRadius: boolean
  geolocationError: string | null
}>()

const emit = defineEmits<{
  'retry-location': []
}>()
</script>

<template>
  <UiCard :padded="false" :classes="{ body: 'p-5' }">
    <div v-if="nearestOffice" class="space-y-3">
      <div class="flex items-center gap-3">
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-blue-50">
          <PhBuildingOffice class="h-5 w-5 text-blue-600" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="text-xs text-gray-500">Kantor</p>
          <p class="truncate text-sm font-medium text-gray-900">{{ nearestOffice.name }}</p>
        </div>
        <UiBadge :color="isInsideRadius ? 'success' : 'danger'">
          {{ isInsideRadius ? 'Dalam area' : 'Luar area' }}
        </UiBadge>
      </div>

      <div class="grid grid-cols-2 gap-3 border-t border-gray-100 pt-3">
        <div>
          <p class="text-xs text-gray-500">Jarak</p>
          <p class="text-sm font-medium whitespace-nowrap text-gray-900">{{ distanceText }}</p>
        </div>
        <div>
          <p class="text-xs text-gray-500">Radius</p>
          <p class="text-sm font-medium whitespace-nowrap text-gray-900">
            {{ nearestOffice.radius_meters }} meter
          </p>
        </div>
      </div>
    </div>

    <div v-else class="py-3 text-center">
      <p class="text-xs text-gray-500">Mendeteksi lokasi...</p>
    </div>

    <div v-if="geolocationError" class="mt-3 rounded-lg border border-red-200 bg-red-50 p-3">
      <p class="text-xs text-red-700">{{ geolocationError }}</p>
      <UiButton size="sm" outline variant="danger" class="mt-2" @click="emit('retry-location')">
        <template #icon>
          <PhNavigationArrow class="h-3 w-3" />
        </template>
        Coba Lagi
      </UiButton>
    </div>
  </UiCard>
</template>
