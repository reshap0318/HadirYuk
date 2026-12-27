import { defineStore } from 'pinia'
import { computed } from 'vue'
import { required, helpers } from '@vuelidate/validators'
import { get, post, type IApiResponse } from '@/plugins/axios'
import { useCrud } from '@/composables'
import swal from '@/plugins/swal'

export interface IShiftAssignment {
  id: number
  user_id: number
  shift_id: number
  start_date: string
  end_date: string | null
  is_active: boolean
  user?: { id: number; name: string; email: string; avatar: string | null }
  shift?: { id: number; name: string; color_code: string; start_time: string; end_time: string }
}

export interface IShiftAssignmentPayload {
  id?: number
  users: number[]
  shift: number
  start_date: string
  end_date: string
}

export interface IBulkAssignResult {
  assigned: IShiftAssignment[]
  skipped: { user_id: number; name: string; reason: string }[]
}

export const useShiftAssignmentStore = defineStore('shiftAssignment', () => {
  const crud = useCrud<IShiftAssignment, IShiftAssignmentPayload>({
    endpoint: '/shifts/assignments',
    entityName: 'penugasan shift',
    initialForm: {
      users: [],
      shift: 0,
      start_date: '',
      end_date: '',
    },
    formRules: {},
    pageSize: 10,
  })

  const formRules = computed(() => ({
    users: {
      required: helpers.withMessage(
        'Karyawan wajib dipilih',
        (value: number[]) => value.length > 0,
      ),
    },
    shift: {
      required: helpers.withMessage('Shift wajib dipilih', (value: number) => value > 0),
    },
    start_date: { required },
    end_date: { required },
  }))

  async function fetchByUserId(userId: number): Promise<IShiftAssignment[]> {
    try {
      const { data } = await get<IApiResponse<IShiftAssignment[]>>(`/shifts/assignments/${userId}`)
      return data.data || []
    } catch (error: any) {
      console.error('Failed to fetch shift assignments by user', error)
      return []
    }
  }

  async function fetchActiveByUserId(userId: number): Promise<IShiftAssignment | null> {
    try {
      const { data } = await get<IApiResponse<IShiftAssignment>>(
        `/shifts/assignments/${userId}/active`,
      )
      return data.data || null
    } catch (error: any) {
      console.error('Failed to fetch active shift assignment', error)
      return null
    }
  }

  async function fetchAllWithSearch(
    page?: number,
    search?: string,
    startDate?: string,
    endDate?: string,
  ) {
    crud.loading.value.Index = true
    const currentPage = page ?? crud.indexData.value.pagination.page
    try {
      const { data } = await get<IApiResponse<IShiftAssignment[]>>('/shifts/assignments', {
        params: {
          page: currentPage,
          page_size: crud.indexData.value.pagination.page_size,
          search: search || undefined,
          start_date: startDate || undefined,
          end_date: endDate || undefined,
        },
      })
      crud.indexData.value.items = data.data || []
      crud.indexData.value.pagination = data.metadata || {
        page: 1,
        page_size: 10,
        total: 0,
        total_pages: 1,
      }
      return crud.indexData.value.items
    } catch (error: any) {
      console.error('Failed to fetch shift assignments', error)
      return []
    } finally {
      crud.loading.value.Index = false
    }
  }

  async function createAssignment() {
    crud.loading.value.Form = true
    try {
      const payload = {
        users: crud.form.users,
        shift: crud.form.shift,
        start_date: crud.form.start_date,
        end_date: crud.form.end_date,
      }
      const { data } = await post<IApiResponse<IBulkAssignResult>>('/shifts/assignments', payload)
      const { assigned, skipped } = data.data
      if (skipped.length === 0) {
        swal.success(
          'Berhasil',
          `Penugasan shift berhasil dibuat untuk ${assigned.length} karyawan.`,
        )
      } else {
        const details = skipped
          .map((s) => `${s.name || `ID ${s.user_id}`} (${s.reason})`)
          .join('; ')
        swal.info(
          'Sebagian Dilewati',
          `${assigned.length} karyawan ditugaskan, ${skipped.length} dilewati: ${details}`,
        )
      }
      await fetchAllWithSearch()
    } catch (error: any) {
      // 422 is silent in the axios interceptor; field errors are shown by the form
      const response = error?.response
      if (response?.status === 422 && !response.data?.errors) {
        swal.error('Gagal', response.data?.message || 'Gagal membuat penugasan shift.')
      }
      throw error
    } finally {
      crud.loading.value.Form = false
    }
  }

  async function create() {
    try {
      await createAssignment()
    } catch (error: any) {
      console.error('Failed to create shift assignment', error)
      throw error
    }
  }

  return {
    ...crud,
    formRules,
    fetchByUserId,
    fetchActiveByUserId,
    fetchAllWithSearch,
    create,
    createAssignment,
  }
})
