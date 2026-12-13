import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { runInNewContext } from 'node:vm'

function worker(windows = []) {
    const listeners = {}
    const shown = []
    const badges = []
    const opened = []
    const self = {
        location: { origin: 'https://app.example' },
        addEventListener: (name, handler) => (listeners[name] = handler),
        registration: { showNotification: async (title, options) => shown.push({ title, ...options }) },
        navigator: { setAppBadge: async (badge) => badges.push(badge) },
        clients: { matchAll: async () => windows, openWindow: async (url) => opened.push(url) },
    }
    runInNewContext(readFileSync(new URL('../../public/sw.js', import.meta.url), 'utf8'), { self, URL })
    function dispatch(name, event) {
        let pending
        listeners[name]({ ...event, waitUntil: (promise) => (pending = promise) })
        assert.ok(pending)
        return pending
    }
    return { shown, badges, opened, dispatch }
}

test('push displays a notification and changes the app badge only when requested', async () => {
    const { shown, badges, dispatch } = worker()
    const message = { body: 'Practice', tag: 'practice', path: '/quiz', badge: 1 }
    await dispatch('push', { data: { json: () => message } })
    assert.equal(shown[0].body, message.body)
    assert.equal(shown[0].tag, message.tag)
    assert.equal(shown[0].data.path, message.path)
    await dispatch('push', { data: { json: () => ({ badge: 0 }) } })
    await dispatch('push', { data: { json: () => JSON.parse('invalid') } })
    assert.deepEqual(badges, [1, 0])
    assert.equal(shown.length, 3)
})

test('notification clicks only open known in-app destinations', async () => {
    const { opened, dispatch } = worker()
    for (const path of ['/settings', '//outside.example']) {
        await dispatch('notificationclick', { notification: { close() {}, data: { path } } })
    }
    assert.deepEqual(opened, ['https://app.example/settings', 'https://app.example/'])
})

test('notification clicks open the target even when an existing SPA window reports a stale URL', async () => {
    const { opened, dispatch } = worker([
        { url: 'https://app.example/settings', focus: () => assert.fail('focused an unrelated page') },
    ])
    await dispatch('notificationclick', { notification: { close() {}, data: { path: '/settings' } } })
    assert.deepEqual(opened, ['https://app.example/settings'])
})
