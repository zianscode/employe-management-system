import type { Session } from './useApi'

export function useSession() {
  const api = useApi()
  const session = useState<Session | null>('ems-session', () => null)
  const checked = useState<number>('ems-session-checked', () => 0)
  async function refresh(force = false) {
    if (!force && checked.value && Date.now() - checked.value < 30000) return session.value
    const result = await api.session()
    session.value = result.data ?? null
    checked.value = Date.now()
    return session.value
  }
  async function login(email: string, password: string) {
    const result = await api.login(email, password)
    if (result.success) {
      clearNuxtData()
      await refresh(true)
    }
    return result
  }
  async function logout() {
    const result = await api.logout()
    if (result.success) {
      clearNuxtData()
      session.value = null
      checked.value = Date.now()
    }
    return result
  }
  return { session, user: computed(() => session.value?.user ?? null), refresh, login, logout }
}
