import { defineStore } from 'pinia'
import { computed } from 'vue'
import { required, minLength, helpers } from '@vuelidate/validators'
import { useCrud } from '@/composables'
import { get, type IApiResponse } from '@/plugins/axios'

export interface IShift {
  id: number
  name: string
  start_time: string
  end_time: string
  break_duration: number
  flexi_minutes: number
  color_code: string
  total_hours: number
}

export interface IShiftPayload {
  id?: number
  name: string
  start_time: string
  end_time: string
  break_duration: number
  flexi_minutes: number
  color_code: string
  total_hours: number
}

export const useShiftStore = defineStore('shift', () => {
  const crud = useCrud<IShift, IShiftPayload>({
    endpoint: '/shifts',
    entityName: 'shift',
    initialForm: {
      name: '',
      start_time: '',
      end_time: '',
      break_duration: 0,
      flexi_minutes: 10,
      color_code: '#3B82F6',
      total_hours: 0,
    },
    formRules: {},
  })

  const formRules = computed(() => ({
    name: { required, minLength: minLength(2) },
    start_time: { required },
    end_time: {
      required,
      timeNotEqual: helpers.withMessage(
        'Waktu selesai tidak boleh sama dengan waktu mulai.',
        (value: string) => {
          if (!value || !crud.form.start_time) return true
          return value !== crud.form.start_time
        },
      ),
    },
    break_duration: {
      required,
      minValue: helpers.withMessage(
        'Durasi istirahat minimal 0 menit.',
        (value: number) => value >= 0,
      ),
    },
    flexi_minutes: {
      required,
      minValue: helpers.withMessage('Flexi time minimal 0 menit.', (value: number) => value >= 0),
    },
    color_code: { required },
  }))

  // without `page` the API returns every shift; fetchAll() only returns one page
  async function fetchAllShifts(): Promise<IShift[]> {
    try {
      const { data } = await get<IApiResponse<IShift[]>>('/shifts')
      return data.data || []
    } catch (error: any) {
      console.error('Failed to fetch all shifts', error)
      return []
    }
  }

  return { ...crud, formRules, fetchAllShifts }
})
