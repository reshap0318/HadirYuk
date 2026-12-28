<script setup lang="ts">
import AuthShell from './AuthShell.vue'
import { FormPassword, UiButton } from '@/components/utils'
import { ref, computed, onMounted } from 'vue'
import useVuelidate from '@vuelidate/core'
import { required, minLength, sameAs } from '@/helpers/validators'
import swal from '@/plugins/swal'
import { useAuthStore } from '@/stores/auth'
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const formData = ref({
  password: '',
  confirmPassword: '',
})

const rules = computed(() => ({
  password: { required, minLength: minLength(6) },
  confirmPassword: {
    required,
    sameAsPassword: sameAs(formData.value.password),
  },
}))

const v$ = useVuelidate(rules, formData)
const isLoading = ref(false)
// After the #, so that it is not sent to the server and logged there. Computed, because another link
// opened in this tab only changes the part after the #.
const token = computed(() => new URLSearchParams(route.hash.slice(1)).get('token'))

onMounted(() => {
  if (!token.value) {
    swal.error('Token tidak valid', 'Token reset password tidak ditemukan di URL.')
    router.push('/login')
  }
})

async function handleResetPassword() {
  const isValid = await v$.value.$validate()
  if (!isValid) return

  if (!token.value) {
    swal.error('Token tidak valid', 'Token reset password tidak valid.')
    return
  }

  isLoading.value = true
  try {
    await authStore.resetPassword(token.value, formData.value.password)
    // The reset has ended this browser's login, unless it is someone else's: HR can open an employee's link.
    if (authStore.token) {
      await authStore.refreshAvatar().catch((error) => {
        if (error?.response?.status === 401) return authStore.logout()
      })
    }
    swal.success('Berhasil', 'Kata sandi berhasil diubah.')
    router.push('/login')
  } catch (error: any) {
    const message = error?.response?.data?.message || 'Gagal mengubah kata sandi.'
    swal.error('Gagal', message)
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <AuthShell title="Reset Password" description="Silakan masukkan kata sandi baru Anda.">
    <form @submit.prevent="handleResetPassword">
      <FormPassword
        v-model="formData.password"
        label="Password Baru"
        placeholder="••••••••"
        class="mb-4"
        :validation="v$.password"
      />

      <FormPassword
        v-model="formData.confirmPassword"
        label="Konfirmasi Password"
        placeholder="••••••••"
        class="mb-6"
        :validation="v$.confirmPassword"
      />

      <UiButton type="submit" full-width :loading="isLoading" class="mb-4">
        Simpan Kata Sandi
      </UiButton>

      <div class="text-center text-sm">
        <router-link to="/login" class="text-primary-600 hover:text-primary-700 font-medium">
          Kembali ke Login
        </router-link>
      </div>
    </form>
  </AuthShell>
</template>
