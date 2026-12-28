<script setup lang="ts">
import AuthShell from './AuthShell.vue'
import { FormInput, UiButton } from '@/components/utils'
import { ref } from 'vue'
import { required, email } from '@/helpers/validators'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import { PhEnvelope } from '@phosphor-icons/vue'
import useVuelidate from '@vuelidate/core'
import swal from '@/plugins/swal'

const router = useRouter()
const authStore = useAuthStore()

const formData = ref({
  email: '',
})

const rules = {
  email: { required, email },
}

const v$ = useVuelidate(rules, formData)
const isLoading = ref(false)

async function handleForgotPassword() {
  const isValid = await v$.value.$validate()
  if (!isValid) return

  isLoading.value = true
  try {
    await authStore.forgotPassword(formData.value.email)
    swal.success(
      'Periksa Email Anda',
      'Kalau email ini terdaftar, tautan untuk mengatur ulang kata sandi segera masuk dan berlaku 1 jam.',
    )
    router.push('/login')
  } catch (error: any) {
    const message = error?.response?.data?.message || 'Gagal mengirim email reset password.'
    swal.error('Gagal', message)
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <AuthShell
    title="Lupa Password"
    description="Masukkan email Anda dan kami akan mengirimkan tautan untuk mengatur ulang kata sandi."
  >
    <form @submit.prevent="handleForgotPassword">
      <FormInput
        v-model="formData.email"
        label="Email"
        type="email"
        class="mb-6"
        placeholder="admin@example.com"
        :validation="v$.email"
        :prefix-icon="PhEnvelope"
      />

      <UiButton type="submit" full-width :loading="isLoading" class="mb-4">
        Kirim Tautan Reset
      </UiButton>

      <div class="text-center text-sm">
        <router-link to="/login" class="text-primary-600 hover:text-primary-700 font-medium">
          Kembali ke Login
        </router-link>
      </div>
    </form>
  </AuthShell>
</template>
