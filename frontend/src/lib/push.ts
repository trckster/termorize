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

function deleteRegistration(subscription: PushSubscription, userID: number) {
    return apiCall('/push-subscriptions', 'DELETE', {
        endpoint: subscription.endpoint,
        expected_user_id: userID,
    })
}

async function removeSubscription(subscription: PushSubscription, userID: number, signingOut = false) {
    const deletion = deleteRegistration(subscription, userID)
    if (signingOut) {
        // A stalled server must not prevent local revocation after sign-out.
        try {
            await Promise.race([deletion, new Promise<void>((resolve) => window.setTimeout(resolve, 1000))])
        } catch (error) {
            if ((error as { status?: number }).status === 412) return
        }
        if (session) return
    } else {
        await deletion
    }
    if (session?.subscription?.endpoint === subscription.endpoint) session.subscription = undefined
    await subscription.unsubscribe()
}

export async function disconnectPush(subscription: PushSubscription) {
    const owner = session
    const current = await currentSubscription()
    if (owner && owner === session && current?.endpoint === subscription.endpoint) {
        await removeSubscription(subscription, owner.userID)
    }
}

export async function disconnectPushOnLogout() {
    const owner = session
    session = undefined
    // Limit how long logout waits, but let a slow lookup finish revoking this browser.
    if (!owner || !supportsPush()) return
    const known = owner.subscription
    const lookup = currentSubscription().then((current) =>
        current && current.endpoint !== known?.endpoint ? current : null
    )
    const cleanup = lookup.then((current) => {
        if (current && !session) return deleteRegistration(current, owner.userID)
    })
    await Promise.race([
        Promise.allSettled([known && removeSubscription(known, owner.userID, true), cleanup]),
        new Promise<void>((resolve) => window.setTimeout(resolve, 1500)),
    ])
    // Only successful logout confirms that an unfamiliar endpoint isn't in another account's session.
    return () => {
        void lookup
            .then((current) => {
                if (current && !session) return current.unsubscribe()
            })
            .catch(() => {})
    }
}

// Never carry a previous account's opt-in into a new session.
export async function checkPush(publicKey?: string) {
    const owner = session
    if (!owner) return null
    const subscription = await currentSubscription()
    if (owner !== session || !subscription) return null
    const { body } = await apiCall<{ enabled: boolean; revoke: boolean }>('/push-subscriptions/status', 'POST', {
        ...subscription.toJSON(),
        expected_user_id: owner.userID,
    })
    if (owner !== session) return null
    if (body.revoke) {
        await subscription.unsubscribe()
        return null
    }
    const key = subscription.options.applicationServerKey
    const currentKey = key && new Uint8Array(key)
    if (publicKey && currentKey && !decodeKey(publicKey).every((byte, i) => byte === currentKey[i])) {
        await removeSubscription(subscription, owner.userID)
        return null
    }
    if (!body.enabled) return null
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
        if (!session) await subscription.unsubscribe()
        return null
    }
    // subscribe() can return another tab's subscription. A failed PUT does not prove it is orphaned.
    await apiCall('/push-subscriptions', 'PUT', { ...subscription.toJSON(), expected_user_id: owner.userID })
    if (owner !== session) {
        if (!session) await removeSubscription(subscription, owner.userID, true)
        return null
    }
    owner.subscription = subscription
    return subscription
}

export function testPush(subscription: PushSubscription) {
    if (!session) throw new Error('No active push session')
    return apiCall('/push-subscriptions/test', 'POST', {
        endpoint: subscription.endpoint,
        expected_user_id: session.userID,
    })
}
