import type { CsvPath } from '~/utils/download'

export function useCsv() {
  const toast = useToast()
  const downloading = ref(false)
  async function exportCsv(path: CsvPath, params: Record<string, string>) {
    if (downloading.value) return
    downloading.value = true
    try { await downloadCSV(path, params) }
    catch (error) { toast.add({ title: error instanceof Error ? error.message : 'Gagal mengekspor CSV', color: 'error' }) }
    finally { downloading.value = false }
  }
  return { downloading, exportCsv }
}
