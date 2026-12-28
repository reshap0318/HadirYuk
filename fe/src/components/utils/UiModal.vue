<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { PhX } from '@phosphor-icons/vue'
import type { TModalSize, UiModalProps } from './types'

const props = withDefaults(defineProps<UiModalProps>(), {
  title: '',
  size: 'md',
  persistent: false,
  classes: () => ({}),
})

const sizeClasses: Record<TModalSize, string> = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-xl',
  '2xl': 'max-w-2xl',
  '3xl': 'max-w-3xl',
  '4xl': 'max-w-4xl',
  '5xl': 'max-w-5xl',
  '6xl': 'max-w-6xl',
  '7xl': 'max-w-7xl',
  full: 'max-w-full',
}

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  close: []
}>()

function close() {
  emit('update:modelValue', false)
  emit('close')
}

function closeUnlessPersistent() {
  if (props.persistent) return
  close()
}

const panel = ref<HTMLElement>()
let opener: Element | null = null

// The dialog takes the focus while it is open and gives it back afterwards
watch(
  () => props.modelValue,
  async (open) => {
    if (open) opener = document.activeElement
    await nextTick()
    if (open) panel.value?.focus()
    else if (opener instanceof HTMLElement) opener.focus()
  },
  { immediate: true },
)

function keepFocusInside(event: KeyboardEvent) {
  const items = panel.value?.querySelectorAll<HTMLElement>(
    'a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex="0"]',
  )
  if (!items?.length) return
  const first = items[0]
  const last = items[items.length - 1]
  const active = document.activeElement
  if (event.shiftKey ? active === first || active === panel.value : active === last) {
    event.preventDefault()
    ;(event.shiftKey ? last : first).focus()
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="props.modelValue" class="fixed inset-0 z-50 overflow-y-auto">
        <!-- Backdrop -->
        <div class="fixed inset-0 bg-black/50 transition-opacity" @click="closeUnlessPersistent" />

        <!-- Modal Panel -->
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <Transition
            enter-active-class="transition duration-200 ease-out"
            enter-from-class="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to-class="opacity-100 translate-y-0 sm:scale-100"
            leave-active-class="transition duration-150 ease-in"
            leave-from-class="opacity-100 translate-y-0 sm:scale-100"
            leave-to-class="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <div
              v-if="props.modelValue"
              ref="panel"
              role="dialog"
              aria-modal="true"
              :aria-label="props.title"
              tabindex="-1"
              :class="[
                'outline-none relative transform overflow-hidden rounded-xl bg-white text-left shadow-xl transition-all sm:my-4 w-full',
                sizeClasses[props.size],
                props.classes.container,
              ]"
              @keydown.esc="closeUnlessPersistent"
              @keydown.tab="keepFocusInside"
            >
              <!-- Header -->
              <div
                :class="[
                  'flex items-center justify-between border-b border-gray-200 px-5 py-4 sm:px-6',
                  props.classes.header,
                ]"
              >
                <slot name="header">
                  <h3 class="text-lg font-semibold text-gray-900">{{ props.title }}</h3>
                </slot>
                <button
                  type="button"
                  aria-label="Tutup"
                  class="-mr-2 rounded-lg p-2 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600"
                  @click="close"
                >
                  <PhX class="h-5 w-5" />
                </button>
              </div>

              <!-- Body -->
              <div :class="['px-5 py-5 sm:px-6', props.classes.body]">
                <slot />
              </div>

              <!-- Footer -->
              <div
                v-if="$slots.footer"
                :class="[
                  'border-t border-gray-200 bg-gray-50 px-6 py-4 flex justify-end gap-3',
                  props.classes.footer,
                ]"
              >
                <slot name="footer" />
              </div>
            </div>
          </Transition>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
