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

for (const path of ['/logout', '/telegram/login/callback']) {
    test(path + ' waits for a delayed cookie renewal in another tab', async (t) => {
        const firstTab = createSessionClient('/api')
        const secondTab = createSessionClient('/api')
        const refresh = Promise.withResolvers()
        const started = Promise.withResolvers()
        const calls = []
        t.mock.method(globalThis, 'fetch', async (url) => {
            calls.push(url)
            if (url === '/api/session/renew') {
                started.resolve()
                return refresh.promise
            }
            return activity()
        })
        await firstTab.request('/me', {})
        await started.promise
        const change = secondTab.request(path, { method: 'POST' })
        await new Promise((resolve) => setImmediate(resolve))
        assert.deepEqual(calls, ['/api/me', '/api/session/renew'])
        refresh.resolve(new Response(null, { status: 204 }))
        await change
        assert.equal(calls.at(-1), '/api' + path)
    })
}

test('denied locks allow login and logout but skip uncoordinated cookie writes', async (t) => {
    t.mock.method(navigator.locks, 'request', async () => {
        throw new DOMException('Denied', 'SecurityError')
    })
    const client = createSessionClient('/api')
    const calls = []
    t.mock.method(globalThis, 'fetch', async (url) => {
        calls.push(url)
        return activity()
    })
    await client.request('/telegram/login/callback', { method: 'POST' })
    await client.request('/me', {})
    await client.request('/logout', { method: 'POST' })
    assert.deepEqual(calls, ['/api/telegram/login/callback', '/api/me', '/api/logout'])
})
