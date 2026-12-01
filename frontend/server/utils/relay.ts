import type { H3Event } from 'h3'
import { SESSION_COOKIE, sessionHeader, upstreamURL } from '#shared/utils/proxy'

const methods = ['GET', 'HEAD', 'POST', 'PATCH', 'DELETE', 'PUT', 'OPTIONS']
const requestHeaders = ['content-type', 'origin', 'sec-fetch-site', 'range', 'if-none-match', 'if-modified-since']
const responseHeaders = ['content-type', 'content-disposition', 'cache-control', 'x-request-id', 'x-content-type-options', 'content-range', 'accept-ranges', 'allow', 'etag', 'last-modified']

export async function relay(event: H3Event, parts: string[]): Promise<Response> {
  const method = getMethod(event)
  if (!methods.includes(method)) {
    return new Response(null, { status: 405, headers: { allow: methods.join(', ') } })
  }
  if (!parts.length || parts.some(part => !/^[\w.-]+$/.test(part) || part === '.' || part === '..')) {
    return new Response(null, { status: 404 })
  }
  try {
    const target = upstreamURL(useRuntimeConfig(event).backendUrl, parts, getRequestURL(event).search)
    const headers = new Headers()
    for (const name of requestHeaders) {
      const value = getRequestHeader(event, name)
      if (value) headers.set(name, value)
    }
    const cookie = sessionHeader(getCookie(event, SESSION_COOKIE))
    if (cookie) headers.set('cookie', cookie)
    const req = toWebRequest(event)
    const signal = AbortSignal.any([req.signal, AbortSignal.timeout(12000)])
    const init: RequestInit & { duplex?: 'half' } = { method, headers, redirect: 'error', signal }
    if (method !== 'GET' && method !== 'HEAD' && req.body) {
      init.body = req.body
      init.duplex = 'half'
    }
    const upstream = await fetch(target, init)
    const outgoing = new Headers()
    for (const name of responseHeaders) {
      const value = upstream.headers.get(name)
      if (value) outgoing.set(name, value)
    }
    if (parts[0] !== 'avatars') outgoing.set('cache-control', 'no-store')
    for (const value of upstream.headers.getSetCookie()) outgoing.append('set-cookie', value)
    return new Response(upstream.body, { status: upstream.status, headers: outgoing })
  } catch {
    const requestId = crypto.randomUUID()
    return Response.json({
      type: 'about:blank', title: 'Bad Gateway', status: 502,
      code: 'BACKEND_UNAVAILABLE', detail: 'Layanan backend tidak dapat dihubungi', requestId
    }, {
      status: 502,
      headers: { 'content-type': 'application/problem+json', 'cache-control': 'no-store', 'x-request-id': requestId }
    })
  }
}
