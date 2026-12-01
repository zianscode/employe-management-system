import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import { sessionHeader, upstreamURL } from '../shared/utils/proxy.ts'
import { request } from '../app/utils/api/transport.ts'

describe('EMS API integration', () => {
  it('preserves backend problem code and detail', async () => {
    const upstream = () => Promise.resolve(Response.json({ code: 'FORBIDDEN', detail: 'Akses ditolak' }, { status: 403 }))
    assert.deepEqual(await request(upstream, '/employees'), { success: false, code: 'FORBIDDEN', message: 'Akses ditolak' })
  })

  it('handles a 204 response without JSON', async () => {
    assert.deepEqual(await request(() => Promise.resolve(new Response(null, { status: 204 })), '/auth/logout', 'POST'), { success: true, message: '' })
  })

  it('redacts internal network failures', async () => {
    const result = await request(() => Promise.reject(new Error('internal host')), '/employees')
    assert.equal(result.code, 'BACKEND_UNAVAILABLE')
    assert.doesNotMatch(result.message, /internal host/)
  })

  it('forwards only a correctly shaped EMS session cookie', () => {
    const token = 'a'.repeat(64)
    assert.equal(sessionHeader(token), 'ems_session=' + token)
    assert.equal(sessionHeader(token + '; other=1'), '')
  })

  it('keeps routes and search on the configured API origin', () => {
    const result = upstreamURL('http://127.0.0.1:8080', ['reports', 'salary.csv'], '?month=9&year=2026')
    assert.equal(result.href, 'http://127.0.0.1:8080/api/v1/reports/salary.csv?month=9&year=2026')
    assert.throws(() => upstreamURL('https://example.test/private', ['auth', 'session']))
    assert.throws(() => upstreamURL('https://user:password@example.test', ['auth', 'session']))
    assert.throws(() => upstreamURL('https://example.test', ['..', 'private']))
    assert.throws(() => upstreamURL('https://example.test', ['https://other.test']))
  })
})
