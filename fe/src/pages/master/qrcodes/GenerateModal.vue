<script setup lang="ts">
import { UiModal, UiButton, FormSelect, FormInput } from '@/components/utils'
import { ref, computed } from 'vue'
import { useQrcodeStore } from '@/stores/qrcode'
import { useLocationStore } from '@/stores/location'
import useVuelidate from '@vuelidate/core'
import { required, helpers } from '@/helpers/validators'

const qrcodeStore = useQrcodeStore()
const locationStore = useLocationStore()

const isVisible = ref(false)
const form = ref({
  office: null as number | null,
  end_date: '',
  end_time: '23:59',
})

const formRules = computed(() => ({
  office: {
    required: helpers.withMessage('Pilih kantor terlebih dahulu.', required),
  },
  end_date: {
    required: helpers.withMessage('Tanggal berakhir wajib diisi.', required),
  },
  end_time: {
    required: helpers.withMessage('Waktu berakhir wajib diisi.', required),
  },
}))

const v$ = useVuelidate(formRules, form)

async function show() {
  await locationStore.fetchAll()
  const today = new Date()
  const yyyy = today.getFullYear()
  const mm = String(today.getMonth() + 1).padStart(2, '0')
  const dd = String(today.getDate()).padStart(2, '0')
  form.value = {
    office: null,
    end_date: `${yyyy}-${mm}-${dd}`,
    end_time: '23:59',
  }
  v$.value.$reset()
  isVisible.value = true
}

async function handleSubmit() {
  await v$.value.$validate()
  if (v$.value.$error) return

  try {
    await qrcodeStore.generate({
      office: form.value.office!,
      end_date: form.value.end_date,
      end_time: form.value.end_time,
    })
    isVisible.value = false
  } catch {
    // Error already handled by store
  }
}

function handleClose() {
  isVisible.value = false
}

defineExpose({ show })
</script>

<template>
  <UiModal v-model="isVisible" title="Buat QR Code" size="md" @close="handleClose">
    <form @submit.prevent="handleSubmit">
      <div class="space-y-4">
        <FormSelect
          v-model="form.office"
          label="Kantor"
          placeholder="Pilih kantor..."
          :options="
            locationStore.indexData.items.map((loc) => ({
              label: loc.name,
              value: loc.id,
            }))
          "
          :validation="v$.office"
        />

        <div class="grid grid-cols-2 gap-4">
          <FormInput
            v-model="form.end_date"
            name="end_date"
            label="Berlaku sampai"
            type="date"
            :validation="v$.end_date"
          />
          <FormInput
            v-model="form.end_time"
            name="end_time"
            label="Jam"
            type="time"
            :validation="v$.end_time"
          />
        </div>

        <p class="text-xs text-gray-500">
          Sesudah waktu ini, QR code tidak bisa dipakai lagi untuk absen.
        </p>
      </div>

      <div class="mt-6 flex justify-end gap-3">
        <UiButton type="button" outline variant="secondary" @click="handleClose">Batal</UiButton>
        <UiButton type="submit" :loading="qrcodeStore.loading.Generate">Buat</UiButton>
      </div>
    </form>
  </UiModal>
</template>
