import { computed, ref, shallowRef } from 'vue'
import { isTelegramWebApp } from '@/lib/telegram'

type InstallPrompt = Event & {
    prompt(): Promise<void>
    userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

const standalone = window.matchMedia('(display-mode: standalone)')
export const inAppWindow = ref(standalone.matches || !!(navigator as Navigator & { standalone?: boolean }).standalone)
const prompt = shallowRef<InstallPrompt>()
const installed = ref(false)
const embedded = window.top !== window || isTelegramWebApp()
const ua = navigator.userAgent
const android = /Android/i.test(ua) && !/; wv\)/i.test(ua)
const ios = /iPhone|iPad|iPod/.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)

export const installMethod = computed(() => {
    if (embedded || installed.value || inAppWindow.value || !window.isSecureContext) return
    if (prompt.value) return 'prompt'
    if (ios) return 'ios'
    if (!android) return
    // Browsers such as Samsung Internet also include Chrome in their user agent.
    if (/SamsungBrowser\//i.test(ua)) return 'samsung'
    if (/Firefox\//i.test(ua)) return 'firefox'
    if (/Chrome\/[\d.]+ (?:Mobile )?Safari\/[\d.]+$/i.test(ua)) return 'chrome'
    return 'android'
})

export function initPwa() {
    if (embedded) return
    standalone.addEventListener('change', (event) => {
        inAppWindow.value = event.matches
    })
    window.addEventListener('beforeinstallprompt', (event) => {
        event.preventDefault()
        prompt.value = event as InstallPrompt
        installed.value = false
    })
    window.addEventListener('appinstalled', () => {
        installed.value = true
        prompt.value = undefined
    })
    // Chrome on Android can also recognize an installed app in a later browser tab.
    const browser = navigator as Navigator & { getInstalledRelatedApps?: () => Promise<{ platform: string }[]> }
    if (android && !inAppWindow.value) {
        browser
            .getInstalledRelatedApps?.()
            .then((apps) => {
                if (apps.some((app) => app.platform === 'webapp')) installed.value = true
            })
            .catch(() => {}) // Detection is optional. The browser menu still works without it.
    }
    if (import.meta.env.PROD && 'serviceWorker' in navigator) {
        navigator.serviceWorker.register('/sw.js').catch((error) => console.warn('Offline page unavailable', error))
    }
}

export async function requestInstall() {
    const event = prompt.value
    if (!event) return
    // A browser prompt can be used once, and only from a user gesture.
    prompt.value = undefined
    await event.prompt()
    if ((await event.userChoice).outcome === 'accepted') installed.value = true
}
