<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { UiBadge } from '@/components/utils'
import type { ITodaysShift } from '@/stores/attendance'
import { PhSun, PhMoon, PhTimer, PhCaretLeft, PhCaretRight } from '@phosphor-icons/vue'

const props = defineProps<{
  shifts: ITodaysShift[]
}>()

const scrollContainer = ref<HTMLDivElement | null>(null)
const currentIndex = ref(0)

const canScrollLeft = computed(() => currentIndex.value > 0)
const canScrollRight = computed(() => currentIndex.value < props.shifts.length - 1)

function getShiftIcon(shift: ITodaysShift) {
  const hour = parseInt(shift.start_time.split(':')[0], 10)
  if (hour >= 5 && hour < 17) return PhSun
  return PhMoon
}

function getShiftStatusColor(shift: ITodaysShift): 'primary' | 'success' | 'danger' | 'neutral' {
  if (shift.status === 'completed') return 'primary'
  if (shift.status === 'active') return 'success'
  if (shift.status === 'missed') return 'danger'
  return 'neutral'
}

function getShiftStatusLabel(shift: ITodaysShift): string {
  if (shift.status === 'completed') return 'Selesai'
  if (shift.status === 'active') return 'Aktif'
  if (shift.status === 'missed') return 'Terlewat'
  return 'Belum Mulai'
}

function formatTime(time: string): string {
  if (!time) return '-'
  const [h, m] = time.split(':')
  const hour = parseInt(h, 10)
  if (hour >= 24) return `${String(hour).padStart(2, '0')}:${m}`
  return `${hour.toString().padStart(2, '0')}:${m}`
}

function formatTimeOnly(iso: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', hour12: false })
}

function formatDuration(minutes: number): string {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

function scrollToIndex(index: number) {
  if (!scrollContainer.value || index < 0 || index >= props.shifts.length) return
  const container = scrollContainer.value
  const cardWidth = container.clientWidth
  container.scrollTo({
    left: cardWidth * index,
    behavior: 'smooth',
  })
  currentIndex.value = index
}

function scroll(direction: 'left' | 'right') {
  const newIndex = direction === 'left' ? currentIndex.value - 1 : currentIndex.value + 1
  scrollToIndex(newIndex)
}

function handleScroll() {
  if (!scrollContainer.value) return
  const container = scrollContainer.value
  const cardWidth = container.clientWidth
  currentIndex.value = Math.round(container.scrollLeft / cardWidth)
}

onMounted(() => {
  if (scrollContainer.value) {
    scrollContainer.value.addEventListener('scroll', handleScroll)
  }
})

onBeforeUnmount(() => {
  if (scrollContainer.value) {
    scrollContainer.value.removeEventListener('scroll', handleScroll)
  }
})
</script>

<template>
  <div>
    <!-- Scrollable container with snap -->
    <div
      ref="scrollContainer"
      class="flex overflow-x-auto scrollbar-hide snap-x snap-mandatory scroll-smooth"
    >
      <div v-for="shift in shifts" :key="shift.id" class="w-full shrink-0 snap-center">
        <!-- Header -->
        <div class="flex items-center gap-3">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg"
            :style="{ backgroundColor: shift.color_code + '20' }"
          >
            <component
              :is="getShiftIcon(shift)"
              class="h-5 w-5"
              :style="{ color: shift.color_code }"
            />
          </div>
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-medium text-gray-900">{{ shift.name }}</p>
            <p class="text-xs whitespace-nowrap text-gray-500 tabular-nums">
              {{ formatTime(shift.start_time) }} - {{ formatTime(shift.end_time) }}
            </p>
          </div>
          <UiBadge :color="getShiftStatusColor(shift)">{{ getShiftStatusLabel(shift) }}</UiBadge>
        </div>

        <!-- Session details -->
        <div v-if="shift.session" class="mt-3 space-y-2 border-t border-gray-100 pt-3">
          <div class="flex items-center justify-between gap-2 text-xs">
            <span class="text-gray-500">Check-in</span>
            <span class="flex items-center gap-1.5 font-medium text-gray-900">
              <UiBadge
                v-if="shift.session.status"
                :color="shift.session.status === 'present' ? 'success' : 'warning'"
              >
                {{ shift.session.status === 'present' ? 'Tepat Waktu' : 'Terlambat' }}
              </UiBadge>
              <span class="tabular-nums">{{ formatTimeOnly(shift.session.time_in || '') }}</span>
            </span>
          </div>
          <div v-if="shift.session.time_out" class="flex items-center justify-between text-xs">
            <span class="text-gray-500">Check-out</span>
            <span class="font-medium text-gray-900 tabular-nums">
              {{ formatTimeOnly(shift.session.time_out) }}
            </span>
          </div>
          <div v-if="shift.session.duration" class="flex items-center justify-between text-xs">
            <span class="text-gray-500">Durasi</span>
            <span class="font-medium text-gray-900">{{ shift.session.duration }}</span>
          </div>

          <UiBadge
            v-if="shift.session.overtime_minutes && shift.session.overtime_minutes > 0"
            color="primary"
          >
            <PhTimer class="h-3.5 w-3.5" />
            Lembur +{{ formatDuration(shift.session.overtime_minutes) }}
          </UiBadge>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="shifts.length > 1" class="mt-3 flex items-center justify-center gap-1.5">
      <button
        type="button"
        class="mr-2 rounded-lg p-1.5 text-gray-600 hover:bg-gray-100 disabled:opacity-30"
        aria-label="Shift sebelumnya"
        :disabled="!canScrollLeft"
        @click="scroll('left')"
      >
        <PhCaretLeft class="h-4 w-4" />
      </button>
      <button
        v-for="(shift, index) in shifts"
        :key="index"
        type="button"
        class="h-1.5 rounded-full transition-all duration-200"
        :class="index === currentIndex ? 'w-6 bg-blue-600' : 'w-1.5 bg-gray-300 hover:bg-gray-400'"
        :aria-label="`Tampilkan shift ${shift.name}`"
        @click="scrollToIndex(index)"
      />
      <button
        type="button"
        class="ml-2 rounded-lg p-1.5 text-gray-600 hover:bg-gray-100 disabled:opacity-30"
        aria-label="Shift berikutnya"
        :disabled="!canScrollRight"
        @click="scroll('right')"
      >
        <PhCaretRight class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
