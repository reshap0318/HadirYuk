<script setup lang="ts">
import {
  UiCard,
  UiButton,
  UiPagination,
  UiEmptyState,
  UiSkeleton,
  UiDropdown,
  UiBadge,
} from '@/components/utils'
import FormModal from './FormModal.vue'
import FacePhotoModal from './FacePhotoModal.vue'
import { ref, onMounted } from 'vue'
import { useUserStore } from '@/stores/user'
import type { IUser } from '@/stores/user'
import {
  PhPlus,
  PhPencil,
  PhTrash,
  PhDotsThreeVertical,
  PhIdentificationCard,
} from '@phosphor-icons/vue'

const userStore = useUserStore()
const formModalRef = ref<InstanceType<typeof FormModal> | null>(null)
const facePhotoModalRef = ref<InstanceType<typeof FacePhotoModal> | null>(null)

const colorPalette = [
  'bg-blue-500',
  'bg-emerald-500',
  'bg-violet-500',
  'bg-amber-500',
  'bg-rose-500',
  'bg-cyan-500',
  'bg-indigo-500',
  'bg-teal-500',
]

function getInitials(name: string): string {
  const words = name.trim().split(/\s+/)
  if (words.length === 1) return words[0].charAt(0).toUpperCase()
  return (words[0].charAt(0) + words[words.length - 1].charAt(0)).toUpperCase()
}

function getAvatarBg(index: number): string {
  return colorPalette[index % colorPalette.length]
}

function formatDate(dateString: string): string {
  const date = new Date(dateString)
  return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}

function openCreate() {
  formModalRef.value?.show()
}

function openEdit(user: IUser) {
  formModalRef.value?.show(user)
}

function openFacePhoto(user: IUser) {
  facePhotoModalRef.value?.show(user)
}

async function handleDelete(id: number) {
  await userStore.remove(id)
}

function handlePageChange(page: number) {
  userStore.fetchAll(page)
}

onMounted(() => {
  userStore.fetchAll()
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header Section -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Pengguna</h1>
        <p class="hidden sm:block text-sm text-gray-600 mt-1">
          Kelola daftar pengguna dalam sistem.
        </p>
      </div>
      <UiButton size="sm" @click="openCreate">
        <template #icon>
          <PhPlus class="w-4 h-4" />
        </template>
        Tambah Pengguna
      </UiButton>
    </div>

    <!-- Loading State -->
    <div v-if="userStore.loading.Index" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <UiSkeleton
        v-for="i in userStore.indexData.pagination.page_size"
        :key="i"
        variant="rect"
        width="w-full"
        height="h-40"
        rounded
      />
    </div>

    <!-- Empty State -->
    <UiEmptyState
      v-else-if="userStore.indexData.items.length === 0"
      :icon="PhPlus"
      title="Belum ada pengguna"
      description="Silakan buat pengguna baru untuk mulai mengelola akses pengguna."
    >
      <UiButton @click="openCreate">
        <template #icon>
          <PhPlus class="w-5 h-5" />
        </template>
        Buat Pengguna Pertama
      </UiButton>
    </UiEmptyState>

    <!-- Data List -->
    <template v-else>
      <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <UiCard
          v-for="(user, index) in userStore.indexData.items"
          :key="user.id"
          :classes="{
            wrapper: 'h-full relative overflow-visible',
            card: 'h-full !overflow-visible',
          }"
        >
          <!-- Content -->
          <div class="flex flex-col">
            <!-- Avatar + Name + Email + Action -->
            <div class="flex items-center gap-3 mb-0">
              <div class="w-10 h-10 rounded-full overflow-hidden shrink-0 shadow-sm">
                <img
                  v-if="user.avatar"
                  :src="user.avatar"
                  :alt="user.name"
                  class="w-full h-full object-cover"
                />
                <div
                  v-else
                  :class="[
                    'flex items-center justify-center w-full h-full text-sm font-bold',
                    getAvatarBg(index),
                  ]"
                >
                  <span class="text-white">{{ getInitials(user.name) }}</span>
                </div>
              </div>
              <div class="min-w-0 flex-1">
                <h3 class="text-base font-semibold text-gray-900 truncate">
                  {{ user.name }}
                </h3>
                <p class="truncate text-sm text-gray-500">{{ user.email }}</p>
              </div>
              <!-- Dropdown Menu -->
              <UiDropdown placement="bottom-right">
                <template #trigger="{ toggle }">
                  <button
                    :aria-label="`Menu ${user.name}`"
                    class="p-1.5 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors"
                    @click="toggle"
                  >
                    <PhDotsThreeVertical class="w-5 h-5" />
                  </button>
                </template>
                <template #default="{ close }">
                  <button
                    class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 hover:bg-gray-50 transition-colors"
                    @click="
                      () => {
                        openEdit(user)
                        close()
                      }
                    "
                  >
                    <PhPencil class="w-4 h-4 text-blue-600" />
                    <span>Edit</span>
                  </button>
                  <button
                    class="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 hover:bg-gray-50 transition-colors"
                    @click="
                      () => {
                        openFacePhoto(user)
                        close()
                      }
                    "
                  >
                    <PhIdentificationCard class="w-4 h-4 text-emerald-600" />
                    <span>Foto Wajah</span>
                  </button>
                  <button
                    class="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-600 hover:bg-red-50 transition-colors"
                    :disabled="userStore.loading.Delete"
                    @click="
                      () => {
                        handleDelete(user.id)
                        close()
                      }
                    "
                  >
                    <PhTrash class="w-4 h-4" />
                    <span>Hapus</span>
                  </button>
                </template>
              </UiDropdown>
            </div>

            <div class="mt-4 flex items-end justify-between gap-3 border-t border-gray-100 pt-3">
              <div v-if="user.roles?.length" class="flex min-w-0 flex-wrap gap-1.5">
                <UiBadge v-for="role in user.roles.slice(0, 2)" :key="role.id">
                  {{ role.name }}
                </UiBadge>
                <UiBadge v-if="user.roles.length > 2" color="neutral">
                  +{{ user.roles.length - 2 }}
                </UiBadge>
              </div>
              <span class="ml-auto text-xs whitespace-nowrap text-gray-500">
                Dibuat {{ formatDate(user.created_at) }}
              </span>
            </div>
          </div>
        </UiCard>
      </div>

      <!-- Pagination -->
      <div class="mt-6 flex justify-center">
        <UiPagination
          :page="userStore.indexData.pagination.page"
          :total-pages="userStore.indexData.pagination.total_pages"
          @update:page="handlePageChange"
        />
      </div>
    </template>
  </div>

  <FormModal ref="formModalRef" />
  <FacePhotoModal ref="facePhotoModalRef" />
</template>
