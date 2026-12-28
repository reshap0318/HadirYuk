import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'
import { get, post } from '@/plugins/axios'
import storage from '@/helpers/storage'
import type { IApiResponse } from '@/plugins/axios'
import { required, email } from '@/helpers/validators'

export interface ILoginPayload {
  email: string
  password: string
}

export interface ILoginResponse {
  token: string
  refresh_token: string
  user: {
    id: number
    name: string
    email: string
    avatar: string | null
    created_at: string
    roles: { id: number; name: string; description: string }[]
    permissions: { id: number; name: string; description: string }[]
  }
}

export interface IRefreshTokenResponse {
  token: string
  refresh_token: string
}

// The user a token was made for. The stored user can be someone else's: every tab writes to the same storage.
function ownerOf(token: string | null): number | null {
  try {
    const payload = token!.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    return JSON.parse(atob(payload)).user_id ?? null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(storage.getItem<string>('token'))
  const refreshToken = ref<string | null>(storage.getItem<string>('refresh_token'))
  const user = ref<ILoginResponse['user'] | null>(storage.getItem<ILoginResponse['user']>('user'))
  const isLoading = ref(false)
  const isAuthenticated = computed((): boolean => !!token.value)

  const form = reactive<ILoginPayload>({
    email: '',
    password: '',
  })

  const formRules = {
    email: {
      required,
      email,
    },
    password: {
      required,
    },
  }

  async function login(): Promise<void> {
    isLoading.value = true
    try {
      const response = await post<IApiResponse<ILoginResponse>>('/auth/login', {
        email: form.email,
        password: form.password,
      })
      const { token: newToken, refresh_token: newRefreshToken, user: userData } = response.data.data

      setTokens(newToken, newRefreshToken)
      user.value = userData

      storage.setItem('token', newToken)
      storage.setItem('refresh_token', newRefreshToken)
      storage.setItem('user', userData)
    } finally {
      isLoading.value = false
    }
  }

  // Earlier access tokens of this login: a request that was still sent with one may be repeated.
  const previousTokens = new Set<string>()
  let renewal: Promise<boolean> | null = null

  function updateUser(changes: Partial<ILoginResponse['user']>): void {
    adoptStoredLogin()
    if (!user.value) return
    user.value = { ...user.value, ...changes }
    // not next to the token of another user's login
    if (storage.getItem<string>('token') === token.value) storage.setItem('user', user.value)
  }

  function setTokens(newToken: string, newRefreshToken: string | null): void {
    if (token.value) previousTokens.add(token.value)
    token.value = newToken
    refreshToken.value = newRefreshToken
  }

  /**
   * Called when the server refused the access token `sentToken`. True means that there is a newer one for the same
   * login, so the request can be repeated; false that the login has ended. Throws if the server could not be asked.
   */
  async function renewToken(sentToken: string): Promise<boolean> {
    if (!token.value) return false
    if (sentToken !== token.value) return previousTokens.has(sentToken)
    // one renewal for all requests that fail together
    renewal ??= requestNewToken().finally(() => (renewal = null))
    return renewal
  }

  async function requestNewToken(): Promise<boolean> {
    if (reloadIfReplaced() || !refreshToken.value) return false
    const oldToken = token.value
    if (storage.getItem<string>('token') !== oldToken) return false // signed out in another tab
    let renewed: IRefreshTokenResponse | null = null
    try {
      const { data } = await post<IApiResponse<IRefreshTokenResponse>>(
        '/auth/refresh',
        { refresh_token: refreshToken.value },
        { hideError: true },
      )
      renewed = data.data
    } catch (error: any) {
      if (error?.response?.status !== 401) throw error
    }
    if (token.value !== oldToken) return false // signed out while waiting
    const stored = storage.getItem<string>('token')
    // another tab signed out, signed in or was faster
    if (stored !== oldToken) return !!stored && !reloadIfReplaced()
    if (!renewed) return false
    setTokens(renewed.token, renewed.refresh_token)
    storage.setItem('token', token.value)
    storage.setItem('refresh_token', refreshToken.value)
    return true
  }

  // Another tab has renewed the token or signed in since: for the same user this tab goes on with that login.
  function adoptStoredLogin(): void {
    const stored = storage.getItem<string>('token')
    const owner = ownerOf(stored)
    if (!stored || stored === token.value || !owner || owner !== ownerOf(token.value)) return
    setTokens(stored, storage.getItem<string>('refresh_token'))
    const storedUser = storage.getItem<ILoginResponse['user']>('user')
    if (storedUser?.id === owner) user.value = storedUser
  }

  // With someone else's login in the storage the page reloads, as clearing the storage would end that login too.
  function reloadIfReplaced(): boolean {
    adoptStoredLogin()
    const stored = storage.getItem<string>('token')
    if (!stored || stored === token.value) return false
    window.location.reload()
    return true
  }

  async function logout(): Promise<void> {
    if (reloadIfReplaced()) return
    if (token.value) {
      // Not awaited, so logging out also works offline. The header is set here because the
      // axios interceptor reads the token only after it has been cleared below.
      // The refresh token still ends the session when the access token has expired.
      post(
        '/auth/logout',
        { refresh_token: refreshToken.value },
        { hideError: true, headers: { Authorization: `Bearer ${token.value}` } },
      ).catch(() => {})
    }
    token.value = null
    previousTokens.clear()
    refreshToken.value = null
    user.value = null
    storage.clearAll()
  }

  // Photo links expire after some hours, but the stored user lives as long as the login.
  async function refreshAvatar(): Promise<void> {
    const { data } = await get<IApiResponse<{ avatar: string | null }>>('/me', { hideError: true })
    updateUser({ avatar: data.data.avatar })
  }

  async function forgotPassword(email: string): Promise<void> {
    await post('/auth/forgot-password', { email })
  }

  async function resetPassword(token: string, new_password: string): Promise<void> {
    await post('/auth/reset-password', { token, new_password }, { hideError: true }) // the page shows it
  }

  return {
    token,
    refreshToken,
    user,
    isLoading,
    form,
    formRules,
    login,
    renewToken,
    logout,
    reloadIfReplaced,
    refreshAvatar,
    updateUser,
    forgotPassword,
    resetPassword,
    isAuthenticated,
  }
})
