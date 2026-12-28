<script setup lang="ts">
import { UiCard } from '@/components/utils'

defineProps<{
  title: string
  description?: string
}>()

const tagline = 'Absensi karyawan jadi lebih mudah.'
</script>

<template>
  <div class="grid min-h-dvh bg-gray-100 lg:grid-cols-2">
    <div class="relative hidden lg:block">
      <!-- the media query keeps phones from downloading the picture -->
      <picture>
        <source media="(min-width: 1024px)" srcset="/login.webp" />
        <img
          src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"
          alt=""
          class="absolute inset-0 h-full w-full object-cover object-bottom"
        />
      </picture>
      <div class="relative px-8 pt-12 text-center text-blue-900">
        <p class="text-4xl font-bold">HadirYuk</p>
        <p class="mt-2 text-base font-medium">{{ tagline }}</p>
      </div>
    </div>

    <div class="flex items-center justify-center px-4 py-8">
      <div class="w-full max-w-md">
        <div class="mb-6 text-center lg:hidden">
          <p class="text-2xl font-bold text-blue-600">HadirYuk</p>
          <p class="mt-1 text-sm text-gray-600">{{ tagline }}</p>
        </div>
        <UiCard :padded="false" :classes="{ body: 'p-6 sm:p-8' }">
          <h1 class="text-center text-xl font-bold text-gray-900">{{ title }}</h1>
          <p v-if="description" class="mt-2 text-center text-sm text-gray-600">{{ description }}</p>
          <div class="mt-6">
            <slot />
          </div>
        </UiCard>
      </div>
    </div>
  </div>
</template>
