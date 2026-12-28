import { defineStore } from 'pinia'
import { reactive, ref } from 'vue'
import { get, post, put, type IApiResponse } from '@/plugins/axios'
import { required, email, minLength, helpers } from '@/helpers/validators'
import { useFormError } from '@/composables/useFormError'
import { uploadFile } from '@/helpers/upload'
import swal from '@/plugins/swal'
import storage from '@/helpers/storage'
import { useAuthStore } from './auth'
import type { IRole } from './role'
import type { IPermission } from './permission'

export interface IProfile {
  id: number
  email: string
  name: string
  avatar: string | null
  face_photo: string | null
  phone: string | null
  department: string | null
  position: string | null
  join_date: string | null
  created_at: string
  roles: IRole[]
  permissions: IPermission[]
}

export interface IProfilePayload {
  name: string
  email: string
  phone: string
  department: string
  position: string
  password: string
  password_confirmation: string
  avatar: File | null
}

export interface IChangePasswordPayload {
  current_password: string
  new_password: string
}

export const useProfileStore = defineStore('profile', () => {
  const profile = ref<IProfile | null>(null)
  const loading = ref<Record<string, boolean>>({
    Fetch: false,
    Update: false,
    ChangePassword: false,
  })

  const form = reactive<IProfilePayload>({
    name: '',
    email: '',
    phone: '',
    department: '',
    position: '',
    password: '',
    password_confirmation: '',
    avatar: null,
  })

  const formRules = {
    name: { required, minLength: minLength(2) },
    email: { required, email },
    password: { minLength: minLength(6) },
    password_confirmation: {
      sameAsPassword: helpers.withMessage(
        'Konfirmasi password tidak cocok',
        (value: string) => !form.password || value === form.password,
      ),
    },
  }

  const changePasswordForm = reactive<IChangePasswordPayload>({
    current_password: '',
    new_password: '',
  })

  const changePasswordFormRules = {
    current_password: { required },
    new_password: { required, minLength: minLength(6) },
  }

  async function fetchProfile() {
    loading.value.Fetch = true
    try {
      const { data } = await get<IApiResponse<IProfile>>('/me')
      profile.value = data.data || null
      if (profile.value) {
        form.name = profile.value.name
        form.email = profile.value.email
        form.phone = profile.value.phone ?? ''
        form.department = profile.value.department ?? ''
        form.position = profile.value.position ?? ''
      }
    } finally {
      loading.value.Fetch = false
    }
  }

  async function updateProfile() {
    loading.value.Update = true
    try {
      const payload: Record<string, any> = {
        name: form.name,
        email: form.email,
        phone: form.phone,
        department: form.department,
        position: form.position,
      }

      if (form.avatar) {
        const uploaded = await uploadFile(form.avatar)
        payload.avatar = uploaded.uuid
      }

      if (form.password) {
        payload.password = form.password
        payload.password_confirmation = form.password_confirmation
      }

      await put<IApiResponse<IProfile>>('/me', payload)

      const { data } = await get<IApiResponse<IProfile>>('/me')
      profile.value = data.data || null

      const authStore = useAuthStore()
      if (profile.value) {
        form.name = profile.value.name
        form.email = profile.value.email
        form.phone = profile.value.phone ?? ''
        form.department = profile.value.department ?? ''
        form.position = profile.value.position ?? ''
        authStore.user = {
          id: profile.value.id,
          name: profile.value.name,
          email: profile.value.email,
          avatar: profile.value.avatar,
          created_at: profile.value.created_at,
          roles: authStore.user?.roles ?? [],
          permissions: authStore.user?.permissions ?? [],
        }
        storage.setItem('user', authStore.user)
      }

      form.password = ''
      form.password_confirmation = ''
      form.avatar = null

      swal.success('Berhasil', 'Profil berhasil diperbarui.')
    } finally {
      loading.value.Update = false
    }
  }

  async function changePassword() {
    loading.value.ChangePassword = true
    useFormError().clear()
    try {
      await post<IApiResponse<void>>('/me/change-password', {
        current_password: changePasswordForm.current_password,
        new_password: changePasswordForm.new_password,
      })

      changePasswordForm.current_password = ''
      changePasswordForm.new_password = ''

      // The server has ended every session of this user, this one included.
      await useAuthStore().logout()
      swal.success('Berhasil', 'Password berhasil diubah. Silakan login kembali.')
    } finally {
      loading.value.ChangePassword = false
    }
  }

  return {
    profile,
    loading,
    form,
    formRules,
    changePasswordForm,
    changePasswordFormRules,
    fetchProfile,
    updateProfile,
    changePassword,
  }
})
