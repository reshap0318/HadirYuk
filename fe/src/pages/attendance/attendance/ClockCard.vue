<script setup lang="ts">
import { UiCard } from '@/components/utils'
import { PhClock } from '@phosphor-icons/vue'

defineProps<{
  formattedDate: string
  formattedTime: string
}>()
</script>

<template>
  <UiCard :padded="false" :classes="{ body: 'p-5' }">
    <div class="flex items-center gap-3">
      <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-blue-50">
        <PhClock class="h-5 w-5 text-blue-600" />
      </div>
      <div class="min-w-0">
        <p class="text-xs text-gray-500">{{ formattedDate }}</p>
        <p class="text-xl font-bold whitespace-nowrap text-gray-900 tabular-nums">
          {{ formattedTime }}
        </p>
      </div>
    </div>
  </UiCard>
</template>
