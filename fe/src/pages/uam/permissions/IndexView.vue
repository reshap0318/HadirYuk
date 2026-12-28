<script setup lang="ts">
import FormModal from './FormModal.vue'
import { UiCard, UiButton, UiPagination, UiEmptyState, UiSkeleton } from '@/components/utils'
import { ref, onMounted } from 'vue'
import { usePermissionStore, type IPermission } from '@/stores'
import { PhPlus, PhPencil, PhTrash } from '@phosphor-icons/vue'

const permissionStore = usePermissionStore()
const formModalRef = ref<InstanceType<typeof FormModal> | null>(null)

function openCreate() {
  formModalRef.value?.show()
}

function openEdit(permission: IPermission) {
  formModalRef.value?.show(permission)
}

async function handleDelete(id: number) {
  await permissionStore.remove(id)
}

function handlePageChange(page: number) {
  permissionStore.fetchAll(page)
}

onMounted(() => {
  permissionStore.fetchAll()
})
</script>

<template>
  <div class="mx-auto md:mx-4">
    <!-- Header Section -->
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="text-xl font-bold sm:text-2xl text-gray-900">Permissions</h1>
        <p class="hidden sm:block text-sm text-gray-600 mt-1">
          Kelola daftar akses permission dalam sistem.
        </p>
      </div>
      <UiButton size="sm" @click="openCreate">
        <template #icon>
          <PhPlus class="w-4 h-4" />
        </template>
        Tambah Permission
      </UiButton>
    </div>

    <!-- Loading State -->
    <div
      v-if="permissionStore.loading.Index"
      class="grid gap-4 sm:grid-cols-1 md:grid-cols-2 lg:grid-cols-3"
    >
      <UiSkeleton
        v-for="i in permissionStore.indexData.pagination.page_size"
        :key="i"
        variant="rect"
        width="w-full"
        height="h-26"
        rounded
      />
    </div>

    <!-- Empty State -->
    <UiEmptyState
      v-else-if="permissionStore.indexData.items.length === 0"
      :icon="PhPlus"
      title="Belum ada Permission"
      description="Silakan buat permission baru untuk mulai mengatur hak akses sistem."
    >
      <UiButton @click="openCreate">
        <template #icon>
          <PhPlus class="w-5 h-5" />
        </template>
        Buat Permission Pertama
      </UiButton>
    </UiEmptyState>

    <!-- No Search Results -->
    <!-- Data List -->
    <div v-else class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      <UiCard
        v-for="permission in permissionStore.indexData.items"
        :key="permission.id"
        :classes="{ wrapper: 'h-full', card: 'h-full' }"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0">
            <h3 class="mb-1 text-base font-semibold break-words text-gray-900">
              {{ permission.name }}
            </h3>
            <p class="text-sm text-gray-600 line-clamp-2">
              {{ permission.description }}
            </p>
          </div>
          <div class="flex items-center gap-1 shrink-0">
            <button
              class="p-1.5 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded-md transition-colors"
              title="Edit"
              aria-label="Edit"
              @click="openEdit(permission)"
            >
              <PhPencil class="w-5 h-5" />
            </button>
            <button
              class="p-1.5 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-md transition-colors"
              title="Hapus"
              aria-label="Hapus"
              :disabled="permissionStore.loading.Delete"
              @click="handleDelete(permission.id)"
            >
              <PhTrash class="w-5 h-5" />
            </button>
          </div>
        </div>
      </UiCard>
    </div>

    <!-- Pagination -->
    <div class="mt-6 flex justify-center">
      <UiPagination
        :page="permissionStore.indexData.pagination.page"
        :total-pages="permissionStore.indexData.pagination.total_pages"
        @update:page="handlePageChange"
      />
    </div>
  </div>

  <FormModal ref="formModalRef" />
</template>
