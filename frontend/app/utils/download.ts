import type { paths } from '#shared/types/api-schema'

export type CsvPath = keyof paths extends infer Path
  ? Path extends `/api/v1${infer Route}.csv` ? `${Route}.csv` : never
  : never

export async function downloadCSV(path: CsvPath, parameters: Record<string, string>) {
  const response = await fetch(`/api/v1${path}?${new URLSearchParams(parameters)}`, { cache: 'no-store' })
  if (!response.ok) {
    const error = await response.json().catch(() => null) as { detail?: string } | null
    throw new Error(error?.detail || 'Gagal mengekspor CSV')
  }
  const name = response.headers.get('Content-Disposition')?.match(/filename="?([a-z0-9.-]+\.csv)"?/i)?.[1]
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = name || 'ekspor.csv'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
