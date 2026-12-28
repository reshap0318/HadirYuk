<script setup lang="ts">
import { computed } from 'vue'
import { UiButton } from '@/components/utils'
import { PhCamera } from '@phosphor-icons/vue'

const props = defineProps<{
  buttonText: string
  buttonColorClass: string
  isButtonDisabled: boolean
  processingAction: boolean
  buttonShiftInfo: string
  isAllDone: boolean
  isInsideRadius: boolean
  userLocation: { latitude: number; longitude: number } | null
}>()

// why the button is disabled, only for reasons the props already carry
const disabledReason = computed(() => {
  if (!props.isButtonDisabled || props.processingAction) return ''
  if (props.buttonText === 'Menunggu Shift...')
    return 'Belum ada shift yang bisa check-in saat ini.'
  if (props.buttonText === 'Tidak Ada Shift') return 'Anda tidak punya shift hari ini.'
  if (props.buttonText === 'Shift Terlewat')
    return 'Jam shift sudah lewat. Hubungi HR kalau Anda sebenarnya hadir.'
  if (props.buttonText !== 'Selesai' && props.userLocation && !props.isInsideRadius)
    return `Anda di luar area kantor. ${props.buttonText} hanya bisa di dalam area.`
  return ''
})

const emit = defineEmits<{
  click: []
}>()
</script>

<template>
  <div class="flex flex-col gap-1.5">
    <UiButton
      size="lg"
      :disabled="isButtonDisabled"
      :loading="processingAction"
      :class="['w-full px-4 py-3 text-base font-semibold transition-all', buttonColorClass]"
      @click="emit('click')"
    >
      <template #icon>
        <PhCamera class="w-5 h-5" />
      </template>
      {{ buttonText }}
    </UiButton>

    <!-- Shift info below button -->
    <p v-if="buttonShiftInfo && !isAllDone" class="text-xs text-center text-gray-500">
      {{ buttonShiftInfo }}
    </p>
    <p v-if="disabledReason" class="text-center text-xs text-red-600">{{ disabledReason }}</p>
  </div>
</template>
