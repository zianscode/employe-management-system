import { h, type VNodeChild } from 'vue'
import { UBadge } from '#components'
import type { TableColumn } from '@nuxt/ui'
import { LEAVE_TYPE_LABELS } from '#shared/constants/leave'

const labels: Record<string, string> = {
  ACTIVE: 'Aktif', PROBATION: 'Masa percobaan', RESIGNED: 'Resign', TERMINATED: 'Diberhentikan',
  PRESENT: 'Hadir', LATE: 'Terlambat', ABSENT: 'Tidak hadir', SICK: 'Sakit',
  PERMISSION: 'Izin / cuti', EARLY_LEAVE: 'Pulang cepat', NOT_YET: 'Belum absen',
  PENDING: 'Menunggu', MANAGER_APPROVED: 'Disetujui atasan', HR_APPROVED: 'Disetujui HR',
  APPROVED: 'Disetujui', REJECTED: 'Ditolak', CANCELLED: 'Dibatalkan', UNPAID: 'Belum dibayar',
  PAID: 'Dibayar', LOCKED: 'Terkunci', INACTIVE: 'Nonaktif', MUST_CHANGE_PASSWORD: 'Wajib ganti password',
  FULL_TIME: 'Full time', PART_TIME: 'Part time', CONTRACT: 'Kontrak', INTERNSHIP: 'Magang', REMOTE: 'Remote', FREELANCE: 'Freelance'
}
export type StatusTone = 'success' | 'warning' | 'error' | 'info' | 'neutral'
const tones: Record<Exclude<StatusTone, 'neutral'>, string[]> = {
  success: ['ACTIVE', 'PRESENT', 'HR_APPROVED', 'APPROVED', 'PAID', 'Dibayar'],
  error: ['ABSENT', 'REJECTED', 'TERMINATED', 'LOCKED'],
  warning: ['LATE', 'EARLY_LEAVE', 'PENDING', 'Pending', 'PROBATION', 'UNPAID', 'MUST_CHANGE_PASSWORD', 'NOT_YET'],
  info: ['SICK', 'PERMISSION', 'MANAGER_APPROVED']
}
const dots: Record<StatusTone, string> = {
  success: 'bg-success', warning: 'bg-warning', error: 'bg-error', info: 'bg-info', neutral: 'bg-(--ui-text-dimmed)'
}
export const statusLabel = (value: string) => labels[value] || value
export const leaveOptions = Object.entries(LEAVE_TYPE_LABELS).map(([value, label]) => ({ value, label }))
export const choice = (values: readonly string[]) => values.map(value => ({ value, label: statusLabel(value) }))
export function statusTone(value: string): StatusTone {
  return (Object.keys(tones) as Exclude<StatusTone, 'neutral'>[]).find(tone => tones[tone].includes(value)) ?? 'neutral'
}
export function statusBadge(value: string) {
  return h(UBadge, { color: statusTone(value), variant: 'soft', label: statusLabel(value) })
}
export function statusDot(value: string, label = statusLabel(value)) {
  return h('span', { class: 'inline-flex items-center gap-2 whitespace-nowrap' }, [
    h('span', { class: ['size-2 shrink-0 rounded-full', dots[statusTone(value)]], 'aria-hidden': 'true' }),
    label
  ])
}
export function fieldColumn<T extends object>(key: keyof T & string, header: string, render?: (item: T) => VNodeChild): TableColumn<T> {
  return { accessorKey: key, header, ...(render ? { cell: ({ row }) => render(row.original) } : {}) }
}
export function searchMatches(query: string, ...values: (string | number | undefined | null)[]) {
  const term = query.trim().toLowerCase()
  return values.some(value => String(value ?? '').toLowerCase().includes(term))
}
export function monthParts(period: string) {
  const [year, month] = period.split('-').map(Number)
  return { year: year ?? 0, month: month ?? 0 }
}
const compact = new Intl.NumberFormat('id-ID', { notation: 'compact', maximumFractionDigits: 1 })
export const compactNumber = (value: number) => compact.format(value)
const shortMonth = new Intl.DateTimeFormat('id-ID', { month: 'short', timeZone: 'UTC' })
const longMonth = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' })
export function periodName(label: string) {
  const [month, year] = label.split('/').map(Number)
  if (!month || !year || month > 12) return { short: label, long: label }
  const date = new Date(Date.UTC(year, month - 1, 1))
  return { short: shortMonth.format(date), long: longMonth.format(date) }
}
const fullDate = new Intl.DateTimeFormat('id-ID', { dateStyle: 'full', timeZone: 'UTC' })
export function parseDate(value: string) {
  const local = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(value)
  const iso = /^(\d{4})-(\d{2})-(\d{2})/.exec(value)
  const parts = local ? [local[3], local[2], local[1]] : iso ? [iso[1], iso[2], iso[3]] : null
  if (!parts) return null
  const date = new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2])))
  return Number.isNaN(date.getTime()) ? null : date
}
export function fullDateLabel(value: string) {
  const date = parseDate(value)
  return date ? fullDate.format(date) : value
}
const longDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
export function dateLabel(value?: string | null) {
  if (!value) return ''
  const date = parseDate(value)
  return date ? longDate.format(date) : value
}
export function dateChip(value: string) {
  const date = parseDate(value)
  return date ? { day: String(date.getUTCDate()), month: shortMonth.format(date) } : null
}
export function percentChange(current: number, previous: number) {
  if (!previous) return null
  return Math.round(((current - previous) / previous) * 100)
}
