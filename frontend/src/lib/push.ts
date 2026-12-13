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

let verifiedSubscription: PushSubscription | null = null

async function currentSubscription() {
    if (!supportsPush()) return null
    const registration = await navigator.serviceWorker.getRegistration('/')
    return registration?.pushManager.getSubscription() ?? null
}

async function removeSubscription(subscription: PushSubscription) {
    if (verifiedSubscription?.endpoint === subscription.endpoint) verifiedSubscription = null
    // Revoke locally even when the session has expired or the server is unreachable.
    await Promise.all([
        apiCall('/push-subscriptions', 'DELETE', { endpoint: subscription.endpoint }),
        subscription.unsubscribe(),
    ])
}

export async function disconnectPush() {
    const subscription = await currentSubscription()
    if (subscription) await removeSubscription(subscription)
}

export async function disconnectPushOnLogout(stillCurrent: () => boolean) {
    // Limit how long logout waits, but let a slow lookup finish revoking this browser.
    if (!supportsPush()) return
    const known = verifiedSubscription
    const revokeCurrent = currentSubscription().then((current) => {
        // Another tab may have replaced the subscription since the last check.
        if (current && current.endpoint !== known?.endpoint && stillCurrent()) return removeSubscription(current)
    })
    await Promise.race([
        Promise.allSettled([known && removeSubscription(known), revokeCurrent]),
        new Promise<void>((resolve) => window.setTimeout(resolve, 1500)),
    ])
}

// Never carry a previous account's opt-in into a new session.
export async function checkPush(publicKey?: string) {
    const subscription = await currentSubscription()
    verifiedSubscription = null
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
    verifiedSubscription = subscription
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
        verifiedSubscription = subscription
        return subscription
    } catch (error) {
        await subscription.unsubscribe()
        throw error
    }
}

export function testPush(subscription: PushSubscription) {
    return apiCall('/push-subscriptions/test', 'POST', { endpoint: subscription.endpoint })
}
