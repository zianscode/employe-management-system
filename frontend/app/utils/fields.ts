import type { FormError } from '@nuxt/ui'

export interface Field<T> {
  name: keyof T & string
  label: string
  type?: 'text' | 'email' | 'tel' | 'date' | 'time' | 'number' | 'textarea' | 'select' | 'combobox' | 'checkbox'
  items?: { label: string; value: string }[]
  required?: boolean
  disabled?: boolean
  min?: number | string
  max?: number | string
  maxLength?: number
  inputmode?: 'text' | 'numeric' | 'tel' | 'email'
  pattern?: RegExp
  hint?: string
  numeric?: boolean
}

export function validateFields<T extends object>(fields: Field<T>[], state: T): FormError[] {
  return fields.flatMap((field) => {
    if (field.disabled) return []
    const value = state[field.name]
    const text = String(value ?? '').trim()
    if (!text) return field.required ? [{ name: field.name, message: 'Wajib diisi' }] : []
    if (field.pattern && !field.pattern.test(text)) return [{ name: field.name, message: field.hint || 'Format tidak valid' }]
    if (field.type === 'email' && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(text)) return [{ name: field.name, message: 'Masukkan email yang valid' }]
    if (field.type === 'number' && (!Number.isFinite(Number(value)) ||
      (field.min !== undefined && Number(value) < Number(field.min)) ||
      (field.max !== undefined && Number(value) > Number(field.max)))) return [{ name: field.name, message: 'Nilai di luar batas yang diizinkan' }]
    return []
  })
}
