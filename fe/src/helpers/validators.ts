import * as v from '@vuelidate/validators'

export const { helpers } = v

// The rules used in the forms, with Indonesian messages
export const required = helpers.withMessage('Wajib diisi.', v.required)
export const email = helpers.withMessage('Format email tidak valid.', v.email)
export const minLength = (min: number) =>
  helpers.withMessage(`Minimal ${min} karakter.`, v.minLength(min))
export const sameAs = (other: unknown) => helpers.withMessage('Isinya tidak sama.', v.sameAs(other))
