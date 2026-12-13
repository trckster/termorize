import apiCall from '@/api/index.ts'
import { isTelegramWebApp } from '@/lib/telegram'

export function supportsPush() {
    return (
        window.top === window &&
        !isTelegramWebApp() &&
        window.isSecureContext &&
        'serviceWorker' in navigator &&
        'PushManager' in window &&
        'Notification' in window
    )
}

async function currentSubscription() {
    if (!supportsPush()) return null
    const registration = await navigator.serviceWorker.getRegistration('/')
    return registration?.pushManager.getSubscription() ?? null
}

async function removeSubscription(subscription: PushSubscription) {
    // Revoke locally even when the session has expired or the server is unreachable.
    try {
        await apiCall('/push-subscriptions', 'DELETE', { endpoint: subscription.endpoint })
    } finally {
        await subscription.unsubscribe()
    }
}

export async function disconnectPush() {
    const subscription = await currentSubscription()
    if (subscription) await removeSubscription(subscription)
}

// Never carry a previous account's opt-in into a new session.
export async function checkPush(publicKey?: string) {
    const subscription = await currentSubscription()
    if (!subscription) return null
    const { body } = await apiCall<{ enabled: boolean }>('/push-subscriptions/status', 'POST', {
        endpoint: subscription.endpoint,
    })
    if (!body.enabled) {
        await subscription.unsubscribe()
        return null
    }
    const key = subscription.options.applicationServerKey
    const currentKey = key && new Uint8Array(key)
    if (publicKey && currentKey && !decodeKey(publicKey).every((byte, i) => byte === currentKey[i])) {
        await removeSubscription(subscription)
        return null
    }
    return subscription
}

function decodeKey(publicKey: string) {
    return Uint8Array.from(atob(publicKey.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0))
}

export async function enablePush(registration: ServiceWorkerRegistration, publicKey: string) {
    // subscribe() can prompt for permission and must run directly from the click.
    const subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: decodeKey(publicKey),
    })
    try {
        await apiCall('/push-subscriptions', 'PUT', subscription.toJSON())
        return subscription
    } catch (error) {
        await subscription.unsubscribe()
        throw error
    }
}

export function testPush(subscription: PushSubscription) {
    return apiCall('/push-subscriptions/test', 'POST', { endpoint: subscription.endpoint })
}
