interface ErrorObject {
  $message: string
  $params?: Record<string, unknown>
  $validator?: string
}

export interface ValidationLike {
  $error: boolean
  $errors: ErrorObject[]
}

export const translateVuelidateError = (field: ValidationLike): string => {
  if (!field.$error) return ''
  return field.$errors.map((e) => e.$message).join(' ')
}
