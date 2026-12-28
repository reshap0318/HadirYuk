<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  color?: 'primary' | 'success' | 'danger' | 'info' | 'warning' | 'neutral'
  size?: 'default' | 'sm' | 'lg'
  outline?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  color: 'primary',
  size: 'default',
  outline: false,
})

const colorClasses = computed(() => {
  const classes = {
    primary: {
      solid: 'bg-blue-100 text-blue-700',
      outline: 'border border-blue-300 text-blue-700',
    },
    success: {
      solid: 'bg-green-100 text-green-700',
      outline: 'border border-green-300 text-green-700',
    },
    danger: { solid: 'bg-red-100 text-red-700', outline: 'border border-red-300 text-red-700' },
    info: { solid: 'bg-sky-100 text-sky-700', outline: 'border border-sky-300 text-sky-700' },
    warning: {
      solid: 'bg-amber-100 text-amber-800',
      outline: 'border border-amber-300 text-amber-800',
    },
    neutral: {
      solid: 'bg-gray-100 text-gray-600',
      outline: 'border border-gray-300 text-gray-600',
    },
  }
  return classes[props.color][props.outline ? 'outline' : 'solid']
})

const sizeClasses = computed(
  () =>
    ({
      default: 'px-2.5 py-0.5 text-xs',
      sm: 'px-1.5 py-0.5 text-xs',
      lg: 'px-3 py-1 text-sm',
    })[props.size],
)
</script>

<template>
  <div
    :class="[
      'inline-flex shrink-0 items-center gap-1 rounded-full font-medium whitespace-nowrap',
      colorClasses,
      sizeClasses,
    ]"
  >
    <slot />
  </div>
</template>
