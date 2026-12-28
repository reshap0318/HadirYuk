<script setup lang="ts">
import {
  UiCard,
  UiButton,
  UiPagination,
  UiEmptyState,
  UiSkeleton,
  UiBadge,
} from '@/components/utils'
import FormModal from './FormModal.vue'
import { usePermission } from '@/composables'
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useShiftAssignmentStore } from '@/stores/shift-assignment'
import type { IShiftAssignment } from '@/stores/shift-assignment'
import { PhPlus, PhPencil, PhTrash, PhCalendar, PhMagnifyingGlass, PhX } from '@phosphor-icons/vue'

const { hasAnyPermission } = usePermission()
const shiftAssignmentStore = useShiftAssignmentStore()
const formModalRef = ref<InstanceType<typeof FormModal> | null>(null)
const searchQuery = ref('')
const filterStartDate = ref('')
const filterEndDate = ref('')
const searchInputRef = ref<HTMLInputElement | null>(null)

function handleShortcut(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
    e.preventDefault()
    searchInputRef.value?.focus()
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleShortcut)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleShortcut)
})

function handleSearchEnter() {
  shiftAssignmentStore.fetchAllWithSearch(
    1,
    searchQuery.value.trim() || undefined,
    filterStartDate.value || undefined,
    filterEndDate.value || undefined,
  )
}

function clearSearch() {
  searchQuery.value = ''
  shiftAssignmentStore.fetchAllWithSearch(
    1,
    undefined,
    filterStartDate.value || undefined,
    filterEndDate.value || undefined,
  )
}

function openCreate() {
  formModalRef.value?.show()
}

function openEdit(assignment: IShiftAssignment) {
  formModalRef.value?.show(assignment)
}

async function handleDelete(id: number) {
  await shiftAssignmentStore.remove(id)
}

function handlePageChange(page: number) {
  shiftAssignmentStore.fetchAllWithSearch(
    page,
    searchQuery.value.trim() || undefined,
    filterStartDate.value || undefined,
    filterEndDate.value || undefined,
  )
}

function handleDateFilter() {
  shiftAssignmentStore.fetchAllWithSearch(
    1,
    searchQuery.value.trim() || undefined,
    filterStartDate.value || undefined,
    filterEndDate.value || undefined,
  )
}

function clearDateFilter() {
  filterStartDate.value = ''
  filterEndDate.value = ''
  shiftAssignmentStore.fetchAllWithSearch(1, searchQuery.value.trim() || undefined)
}

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

function formatTime(timeStr: string): string {
  if (!timeStr) return ''
  const [h, m] = timeStr.split(':')
  return `${h}:${m}`
}

function getInitials(name: string): string {
  if (!name) return '?'
  const parts = name.split(' ').filter(Boolean)
  if (parts.length === 1) return parts[0][0]?.toUpperCase() || '?'
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase()
}

onMounted(() => {
  shiftAssignmentStore.fetchAllWithSearch()
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header Section -->
    <div class="mb-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Penugasan Shift</h1>
        <p class="mt-1 hidden text-sm text-gray-600 sm:block">
          Kelola penugasan shift untuk karyawan.
        </p>
      </div>
      <UiButton v-permission="['shift-assign.create']" size="sm" @click="openCreate">
        <template #icon>
          <PhPlus class="w-4 h-4" />
        </template>
        Tugaskan Shift
      </UiButton>
    </div>

    <!-- Search + Date Filter -->
    <div
      v-if="
        !shiftAssignmentStore.loading.Index &&
        (shiftAssignmentStore.indexData.items.length > 0 ||
          searchQuery ||
          filterStartDate ||
          filterEndDate)
      "
      class="mb-6"
    >
      <div class="flex flex-col sm:flex-row gap-3">
        <!-- Search Bar -->
        <div class="relative flex-1">
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-4">
            <PhMagnifyingGlass class="h-5 w-5 text-gray-400" />
          </div>
          <input
            ref="searchInputRef"
            v-model="searchQuery"
            type="text"
            aria-label="Cari penugasan shift"
            placeholder="Cari karyawan, email, atau shift..."
            class="block w-full rounded-xl border border-gray-200 bg-white py-2.5 pl-12 pr-24 text-sm text-gray-900 placeholder:text-gray-400 shadow-sm outline-none transition-all focus:border-blue-400 focus:ring-2 focus:ring-blue-100"
            @keyup.enter="handleSearchEnter"
          />
          <div v-if="searchQuery" class="absolute inset-y-0 right-0 flex items-center pr-2">
            <button
              type="button"
              class="flex items-center gap-1.5 rounded-lg bg-gray-100 px-2.5 py-1.5 text-xs font-medium text-gray-500 hover:bg-red-50 hover:text-red-600 transition-colors"
              @click="clearSearch"
            >
              <PhX class="h-3.5 w-3.5" />
              <span>Bersihkan</span>
            </button>
          </div>
          <div v-else class="absolute inset-y-0 right-0 flex items-center pr-4">
            <span class="rounded-md bg-gray-50 px-2 py-0.5 text-xs text-gray-400">Enter</span>
          </div>
        </div>

        <!-- Date Filter -->
        <div class="flex items-center gap-2 shrink-0">
          <input
            v-model="filterStartDate"
            type="date"
            aria-label="Dari tanggal"
            class="min-w-0 flex-1 sm:flex-none rounded-xl border border-gray-200 bg-white px-3 py-2.5 text-sm text-gray-700 shadow-sm outline-none transition-all focus:border-blue-400 focus:ring-2 focus:ring-blue-100"
            @change="handleDateFilter"
          />
          <span class="text-sm text-gray-400">s/d</span>
          <input
            v-model="filterEndDate"
            type="date"
            aria-label="Sampai tanggal"
            class="min-w-0 flex-1 sm:flex-none rounded-xl border border-gray-200 bg-white px-3 py-2.5 text-sm text-gray-700 shadow-sm outline-none transition-all focus:border-blue-400 focus:ring-2 focus:ring-blue-100"
            @change="handleDateFilter"
          />
          <button
            v-if="filterStartDate || filterEndDate"
            type="button"
            class="flex items-center gap-1.5 rounded-lg bg-gray-100 px-2.5 py-2.5 text-xs font-medium text-gray-500 hover:bg-red-50 hover:text-red-600 transition-colors shrink-0"
            @click="clearDateFilter"
          >
            <PhX class="h-3.5 w-3.5" />
            <span>Reset</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="shiftAssignmentStore.loading.Index">
      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <UiSkeleton
          v-for="i in shiftAssignmentStore.indexData.pagination.page_size"
          :key="i"
          variant="rect"
          width="w-full"
          height="h-36"
          rounded
        />
      </div>
    </div>

    <!-- Empty State -->
    <UiEmptyState
      v-else-if="
        shiftAssignmentStore.indexData.items.length === 0 &&
        !searchQuery &&
        !filterStartDate &&
        !filterEndDate
      "
      :icon="PhCalendar"
      title="Belum ada Penugasan Shift"
      description="Silakan buat penugasan shift baru untuk mulai mengatur jadwal karyawan."
    >
      <UiButton v-permission="['shift-assign.create']" size="lg" @click="openCreate">
        <template #icon>
          <PhPlus class="w-5 h-5" />
        </template>
        Buat Penugasan Pertama
      </UiButton>
    </UiEmptyState>

    <!-- No Search Results -->
    <UiEmptyState
      v-else-if="shiftAssignmentStore.indexData.items.length === 0"
      :icon="PhMagnifyingGlass"
      title="Tidak Ditemukan"
      description="Tidak ada hasil yang cocok dengan filter yang diterapkan."
    />

    <!-- Data Grid -->
    <template v-else>
      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <UiCard
          v-for="assignment in shiftAssignmentStore.indexData.items"
          :key="assignment.id"
          :padded="false"
          :classes="{ card: 'h-full', body: 'p-5' }"
        >
          <div class="flex items-center gap-3">
            <img
              v-if="assignment.user?.avatar"
              :src="assignment.user.avatar"
              :alt="assignment.user.name"
              class="h-10 w-10 shrink-0 rounded-full object-cover"
            />
            <div
              v-else
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-blue-100 text-sm font-bold text-blue-700"
            >
              {{ getInitials(assignment.user?.name || '') }}
            </div>
            <div class="min-w-0 flex-1">
              <h3 class="truncate text-sm font-semibold text-gray-900">
                {{ assignment.user?.name || 'Tanpa nama' }}
              </h3>
              <p class="truncate text-xs text-gray-500">{{ assignment.user?.email || '' }}</p>
            </div>
            <div class="flex shrink-0">
              <button
                v-permission="['shift-assign.update']"
                type="button"
                class="rounded-lg p-2 text-gray-500 transition-colors hover:bg-blue-50 hover:text-blue-600"
                aria-label="Edit penugasan"
                title="Edit"
                @click="openEdit(assignment)"
              >
                <PhPencil class="h-4 w-4" />
              </button>
              <button
                v-permission="['shift-assign.delete']"
                type="button"
                class="rounded-lg p-2 text-gray-500 transition-colors hover:bg-red-50 hover:text-red-600"
                aria-label="Hapus penugasan"
                title="Hapus"
                :disabled="shiftAssignmentStore.loading.Delete"
                @click="handleDelete(assignment.id)"
              >
                <PhTrash class="h-4 w-4" />
              </button>
            </div>
          </div>

          <div class="mt-3 flex flex-wrap gap-1.5">
            <UiBadge>
              <span
                class="h-1.5 w-1.5 rounded-full"
                :style="{ backgroundColor: assignment.shift?.color_code || '#3B82F6' }"
              />
              {{ assignment.shift?.name || '-' }} ·
              {{ assignment.shift?.start_time ? formatTime(assignment.shift.start_time) : '-' }} -
              {{ assignment.shift?.end_time ? formatTime(assignment.shift.end_time) : '-' }}
            </UiBadge>
            <UiBadge :color="assignment.is_active ? 'success' : 'neutral'">
              {{ assignment.is_active ? 'Aktif' : 'Tidak Aktif' }}
            </UiBadge>
          </div>

          <div class="mt-3 border-t border-gray-100 pt-3">
            <p class="text-xs text-gray-500">Periode</p>
            <p class="text-sm font-medium text-gray-900">
              <span class="whitespace-nowrap">{{ formatDate(assignment.start_date) }}</span>
              -
              <span class="whitespace-nowrap">{{
                assignment.end_date ? formatDate(assignment.end_date) : 'Berlangsung'
              }}</span>
            </p>
          </div>
        </UiCard>
      </div>

      <!-- Pagination -->
      <div class="mt-8 flex justify-center">
        <UiPagination
          :page="shiftAssignmentStore.indexData.pagination.page"
          :total-pages="shiftAssignmentStore.indexData.pagination.total_pages"
          @update:page="handlePageChange"
        />
      </div>
    </template>
  </div>

  <FormModal
    v-if="hasAnyPermission(['shift-assign.create', 'shift-assign.update'])"
    ref="formModalRef"
  />
</template>
