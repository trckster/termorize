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

let session: { userID: number; subscription?: PushSubscription } | undefined

export function setPushAccount(userID?: number) {
    session = userID ? { userID } : undefined
    if (session) void checkPush().catch(() => {})
}

async function currentSubscription() {
    if (!supportsPush()) return null
    const registration = await navigator.serviceWorker.getRegistration('/')
    return registration?.pushManager.getSubscription() ?? null
}

async function removeSubscription(subscription: PushSubscription) {
    if (session?.subscription?.endpoint === subscription.endpoint) session.subscription = undefined
    // Revoke locally even when the session has expired or the server is unreachable.
    await Promise.all([
        apiCall('/push-subscriptions', 'DELETE', { endpoint: subscription.endpoint }),
        subscription.unsubscribe(),
    ])
}

export async function disconnectPush() {
    const owner = session
    const subscription = await currentSubscription()
    if (subscription && owner === session) await removeSubscription(subscription)
}

export async function disconnectPushOnLogout() {
    const known = session?.subscription
    session = undefined
    // Limit how long logout waits, but let a slow lookup finish revoking this browser.
    if (!supportsPush()) return
    const revokeCurrent = currentSubscription().then((current) => {
        // Another tab may have replaced the subscription since the last check.
        if (current && current.endpoint !== known?.endpoint && !session) return removeSubscription(current)
    })
    await Promise.race([
        Promise.allSettled([known && removeSubscription(known), revokeCurrent]),
        new Promise<void>((resolve) => window.setTimeout(resolve, 1500)),
    ])
}

// Never carry a previous account's opt-in into a new session.
export async function checkPush(publicKey?: string) {
    const owner = session
    if (!owner) return null
    const subscription = await currentSubscription()
    if (owner !== session || !subscription) return null
    const { body } = await apiCall<{ enabled: boolean }>('/push-subscriptions/status', 'POST', {
        endpoint: subscription.endpoint,
    })
    if (owner !== session) return null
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
    owner.subscription = subscription
    return subscription
}

function decodeKey(publicKey: string) {
    return Uint8Array.from(atob(publicKey.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0))
}

export async function enablePush(registration: ServiceWorkerRegistration, publicKey: string) {
    const owner = session
    if (!owner) return null
    // subscribe() can prompt for permission and must run directly from the click.
    const subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: decodeKey(publicKey),
    })
    if (owner !== session) {
        await subscription.unsubscribe()
        return null
    }
    try {
        await apiCall('/push-subscriptions', 'PUT', { ...subscription.toJSON(), expected_user_id: owner.userID })
    } catch (error) {
        await subscription.unsubscribe()
        throw error
    }
    if (owner !== session) {
        await removeSubscription(subscription)
        return null
    }
    owner.subscription = subscription
    return subscription
}

export function testPush(subscription: PushSubscription) {
    return apiCall('/push-subscriptions/test', 'POST', { endpoint: subscription.endpoint })
}
