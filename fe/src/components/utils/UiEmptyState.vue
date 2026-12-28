<script setup lang="ts">
import type { UiEmptyStateProps } from './types'

const props = withDefaults(defineProps<UiEmptyStateProps>(), {
  icon: undefined,
  description: '',
  variant: 'default',
  classes: () => ({}),
})
</script>

<template>
  <div
    :class="[
      'px-4 text-center',
      // compact sits inside a table or card that already has a frame
      props.variant !== 'compact' && 'rounded-xl border border-dashed border-gray-300 bg-white',
      props.classes.wrapper,
      props.variant === 'compact' ? 'py-8' : 'py-16',
    ]"
  >
    <div
      v-if="props.icon"
      :class="[
        'inline-flex items-center justify-center rounded-full mb-4',
        props.classes.icon,
        props.variant === 'compact' ? 'w-12 h-12' : 'w-14 h-14',
        'bg-blue-50 text-blue-600',
      ]"
    >
      <component :is="props.icon" :class="props.variant === 'compact' ? 'w-6 h-6' : 'w-7 h-7'" />
    </div>
    <h3
      :class="[
        'font-semibold text-gray-900 mb-2',
        props.classes.title,
        props.variant === 'compact' ? 'text-base' : 'text-lg',
      ]"
    >
      {{ props.title }}
    </h3>
    <p v-if="props.description" :class="['mb-6 text-sm text-gray-600', props.classes.description]">
      {{ props.description }}
    </p>
    <slot />
  </div>
</template>
