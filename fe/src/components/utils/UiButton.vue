<script setup lang="ts">
import { computed } from 'vue'
import type { UiButtonProps } from './types'

const props = withDefaults(defineProps<UiButtonProps>(), {
  type: 'button',
  disabled: false,
  loading: false,
  variant: 'primary',
  outline: false,
  size: 'md',
  rounded: 'md',
  fullWidth: false,
  loadingText: 'Memuat...',
})

const solidClasses: Record<string, string> = {
  primary: 'bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500 border border-transparent',
  secondary:
    'bg-gray-100 text-gray-700 hover:bg-gray-200 focus:ring-gray-400 border border-transparent',
  danger: 'bg-red-600 text-white hover:bg-red-700 focus:ring-red-500 border border-transparent',
  success:
    'bg-green-600 text-white hover:bg-green-700 focus:ring-green-500 border border-transparent',
}

const outlineClasses: Record<string, string> = {
  primary: 'bg-white border border-blue-300 text-blue-700 hover:bg-blue-50 focus:ring-blue-500',
  secondary: 'bg-white border border-gray-300 text-gray-700 hover:bg-gray-50 focus:ring-gray-400',
  danger: 'bg-white border border-red-300 text-red-700 hover:bg-red-50 focus:ring-red-500',
  success: 'bg-white border border-green-300 text-green-700 hover:bg-green-50 focus:ring-green-500',
}

const sizeClasses: Record<string, string> = {
  sm: 'px-3 py-1.5 text-sm',
  md: 'px-4 py-2 text-base',
  lg: 'px-6 py-3 text-lg',
}

const roundedClasses: Record<string, string> = {
  none: 'rounded-none',
  sm: 'rounded-sm',
  md: 'rounded-lg',
  lg: 'rounded-lg',
  full: 'rounded-full',
}

const buttonClass = computed(() => {
  const variantClass = props.outline ? outlineClasses[props.variant] : solidClasses[props.variant]

  return [
    'inline-flex items-center justify-center gap-2 font-medium whitespace-nowrap transition focus:outline-none focus:ring-2',
    'disabled:cursor-not-allowed disabled:opacity-50',
    variantClass,
    sizeClasses[props.size],
    roundedClasses[props.rounded],
    props.fullWidth && 'w-full',
  ]
})
</script>

<template>
  <button :type="props.type" :disabled="props.disabled || props.loading" :class="buttonClass">
    <template v-if="!props.loading">
      <slot name="icon">
        <component :is="props.leadingIcon" v-if="props.leadingIcon" class="h-4 w-4" />
      </slot>
      <slot />
    </template>
    <span v-else>{{ props.loadingText }}</span>
  </button>
</template>
