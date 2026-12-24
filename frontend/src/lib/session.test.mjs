import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createSessionClient } from './session.ts'

const activity = () => new Response(null, { headers: { 'X-Renew-Session': '1' } })

test('cookie activity coalesces concurrent renewals and preserves the original response', async (t) => {
    const client = createSessionClient('/api')
    const requests = []
    const refresh = Promise.withResolvers()
    t.mock.method(globalThis, 'fetch', async (url, options) => {
        if (url === '/api/session/renew') {
            requests.push(options)
            return refresh.promise
        }
        return activity()
    })
    await Promise.all([client.request('/me', {}), client.request('/me', {})])
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(requests.length, 1)
    assert.equal(requests[0].credentials, 'include')
    assert.equal(requests[0].method, 'POST')
    refresh.resolve(new Response(null, { status: 204 }))
})

test('a Mini App uses the renewed bearer and ignores late renewals after logout', async (t) => {
    const client = createSessionClient('/api')
    client.setToken('original')
    const tokens = []
    let refresh = Promise.withResolvers()
    t.mock.method(globalThis, 'fetch', async (url, options) => {
        if (url === '/api/session/renew') {
            assert.equal(options.credentials, 'omit')
            assert.equal(options.headers.Authorization, tokens.at(-1))
            return refresh.promise
        }
        tokens.push(options.headers.get('Authorization'))
        return activity()
    })
    await client.request('/me', {})
    refresh.resolve(Response.json({ access_token: 'renewed' }))
    await new Promise((resolve) => setImmediate(resolve))
    refresh = Promise.withResolvers()
    await client.request('/me', {})
    assert.deepEqual(tokens, ['Bearer original', 'Bearer renewed'])
    client.setToken()
    refresh.resolve(Response.json({ access_token: 'late' }))
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(client.hasToken(), false)
})
