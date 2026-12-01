export const SESSION_COOKIE = 'ems_session'

export function sessionHeader(token: string | undefined): string {
  return token && /^[0-9a-f]{64}$/.test(token) ? `${SESSION_COOKIE}=${token}` : ''
}

export function upstreamURL(origin: string, parts: string[], search = ''): URL {
  const target = new URL(origin)
  if (!['http:', 'https:'].includes(target.protocol) || target.username || target.password ||
    target.pathname !== '/' || target.search || target.hash) {
    throw new Error('NUXT_BACKEND_URL must be an HTTP(S) origin')
  }
  if (!parts.length || parts.some(part => !/^[\w.-]+$/.test(part) || part === '.' || part === '..')) {
    throw new Error('Invalid API path')
  }
  target.pathname = '/api/v1/' + parts.map(encodeURIComponent).join('/')
  target.search = search
  return target
}
