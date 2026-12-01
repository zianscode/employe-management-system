import type { Result } from '~/utils/api/transport'

export function useFeedback() {
  const toast = useToast()
  const busy = ref(false)
  function notify(result: Result, successMessage = 'Perubahan tersimpan') {
    toast.add({ title: result.message || (result.success ? successMessage : 'Permintaan gagal'), color: result.success ? 'success' : 'error' })
  }
  async function submit<T>(action: () => Promise<Result<T>>, after?: (data: T | undefined) => void | Promise<void>) {
    if (busy.value) return false
    busy.value = true
    try {
      const result = await action()
      notify(result)
      if (result.success) await after?.(result.data)
      return result.success
    } finally {
      busy.value = false
    }
  }
  return { busy, notify, submit }
}
