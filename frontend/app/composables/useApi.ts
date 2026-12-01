import { hrAPI } from '~/utils/api/hr'
import { attendanceLeaveAPI } from '~/utils/api/attendance-leave'
import { payrollReportsAPI } from '~/utils/api/payroll-reports'
import { request, type Transport } from '~/utils/api/transport'
import type { components } from '#shared/types/api-schema'

export type Session = components['schemas']['Session']

export function useApi() {
  const fetch = useRequestFetch()
  const transport: Transport = async (path, init) => {
    const response = await fetch.raw(`/api/v1${path}`, {
      method: init?.method,
      headers: init?.headers,
      body: init?.body,
      signal: init?.signal ?? undefined,
      responseType: 'stream',
      ignoreResponseError: true,
      retry: 0
    })
    if (import.meta.client && response.status === 401 && !path.startsWith('/auth/')) {
      clearNuxtState('ems-session-checked')
    }
    return response
  }
  return {
    transport,
    ...hrAPI(transport),
    ...attendanceLeaveAPI(transport),
    ...payrollReportsAPI(transport),
    session: () => request<Session>(transport, '/auth/session'),
    login: (email: string, password: string) => request(transport, '/auth/login', 'POST', { email, password }),
    logout: () => request(transport, '/auth/logout', 'POST')
  }
}
