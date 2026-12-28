declare module 'axios' {
  interface AxiosRequestConfig {
    cancelPreviousRequests?: boolean
    isRepeated?: boolean
    hideError?: boolean
    hideError400?: boolean
    hideError401?: boolean
    hideError403?: boolean
    hideError404?: boolean
    hideError409?: boolean
    hideError429?: boolean
    hideError500?: boolean
    hideError502?: boolean
    hideError503?: boolean
    hideError504?: boolean
    hideErrorNetwork?: boolean
  }
}

import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { useAuthStore } from '@/stores/auth'
import { useFormError } from '@/composables/useFormError'
import swal from './swal'

export interface IApiMetadata {
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface IApiResponse<TData> {
  code: number
  message: string
  data: TData
  metadata?: IApiMetadata
}

export const ApiMetadataDefaults: IApiMetadata = {
  total: 0,
  page: 1,
  page_size: 9,
  total_pages: 1,
}

const api: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor
api.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    const token = authStore.token
    if (token && !config.headers.Authorization) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

// Response interceptor
let isHandling401 = false

api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const config = error.config

    // The access token lasts a day, the login longer: get a new token and repeat the request, once.
    const sentToken = String(config?.headers?.Authorization ?? '').replace('Bearer ', '')
    if (
      error.response?.status === 401 &&
      sentToken &&
      !config.isRepeated &&
      !config.url?.startsWith('/auth/')
    ) {
      try {
        if (await useAuthStore().renewToken(sentToken)) {
          return api({
            ...config,
            isRepeated: true,
            headers: { ...config.headers, Authorization: undefined },
          })
        }
      } catch (renewalError) {
        error = renewalError // the server could not be asked: a failed request, not the end of the login
      }
    }

    const shouldHideAll = config?.hideError === true

    // Network error (no response)
    if (!error.response) {
      if (!shouldHideAll && !config?.hideErrorNetwork) {
        if (error.code === 'ECONNABORTED') {
          swal.error('Koneksi Lambat', 'Server terlalu lama menjawab. Coba lagi.')
        } else if (error.message === 'Network Error') {
          swal.error(
            'Tidak Terhubung',
            'Server tidak bisa dihubungi. Periksa koneksi internet Anda.',
          )
        } else {
          swal.error('Gagal', 'Terjadi kesalahan. Coba lagi.')
        }
      }
      return Promise.reject(error)
    }

    const status = error.response.status
    const data = error.response.data
    const message = data?.message

    if (shouldHideAll) {
      return Promise.reject(error)
    }

    switch (status) {
      case 400:
        if (!config?.hideError400) {
          swal.error('Gagal', message || 'Permintaan tidak valid. Periksa isian Anda.')
        }
        break

      case 401:
        // A late answer to a request from before a logout must not end the session that is open now.
        if (
          !config?.hideError401 &&
          config?.headers?.Authorization === `Bearer ${useAuthStore().token}`
        ) {
          if (!isHandling401 && !useAuthStore().reloadIfReplaced()) {
            isHandling401 = true
            swal.error('Sesi Berakhir', message || 'Silakan login lagi.').then(() => {
              const authStore = useAuthStore()
              authStore.logout().finally(() => {
                isHandling401 = false
                if (!window.location.pathname.includes('/login')) {
                  window.location.href = '/login'
                }
              })
            })
          }
        }
        break

      case 403:
        if (!config?.hideError403) {
          swal.error('Akses Ditolak', 'Anda tidak punya izin untuk ini.')
        }
        break

      case 404:
        if (!config?.hideError404) {
          swal.error('Tidak Ditemukan', message || 'Data tidak ditemukan.')
        }
        break

      case 409:
        if (!config?.hideError409) {
          swal.error('Gagal', message || 'Data ini bentrok dengan data yang sudah ada.')
        }
        break

      case 422:
        if (data?.errors) {
          const formError = useFormError()
          formError.set(data.errors)
        }
        break

      case 429:
        if (!config?.hideError429) {
          swal.error('Terlalu Banyak Permintaan', message || 'Tunggu sebentar, lalu coba lagi.')
        }
        break

      case 500:
        if (!config?.hideError500) {
          swal.error('Gagal', message || 'Terjadi kesalahan di server. Coba lagi nanti.')
        }
        break

      case 502:
        if (!config?.hideError502) {
          swal.error('Server Tidak Tersedia', message || 'Coba lagi beberapa saat lagi.')
        }
        break

      case 503:
        if (!config?.hideError503) {
          swal.error('Server Tidak Tersedia', message || 'Coba lagi beberapa saat lagi.')
        }
        break

      case 504:
        if (!config?.hideError504) {
          swal.error('Koneksi Lambat', message || 'Server terlalu lama menjawab. Coba lagi nanti.')
        }
        break

      default:
        if (status >= 500) {
          swal.error('Gagal', message || 'Terjadi kesalahan di server.')
        } else if (status >= 400) {
          swal.error(`Error ${status}`, message || 'Terjadi kesalahan. Coba lagi.')
        }
        break
    }

    return Promise.reject(error)
  },
)

// Helper methods
const get = <T = unknown>(url: string, config?: AxiosRequestConfig): Promise<AxiosResponse<T>> => {
  return api.get<T>(url, config)
}

const post = <T = unknown>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig,
): Promise<AxiosResponse<T>> => {
  return api.post<T>(url, data, config)
}

const put = <T = unknown>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig,
): Promise<AxiosResponse<T>> => {
  return api.put<T>(url, data, config)
}

const patch = <T = unknown>(
  url: string,
  data?: unknown,
  config?: AxiosRequestConfig,
): Promise<AxiosResponse<T>> => {
  return api.patch<T>(url, data, config)
}

const del = <T = unknown>(url: string, config?: AxiosRequestConfig): Promise<AxiosResponse<T>> => {
  return api.delete<T>(url, config)
}

export { get, post, put, patch, del }
export default api
