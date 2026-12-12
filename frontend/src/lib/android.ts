import { ref, shallowRef, watch } from 'vue'
import { useTheme } from '@/composables/useTheme'

export const isAndroid = import.meta.env.MODE === 'android'

type UpdateState = {
    installed: string
    status:
        | 'idle'
        | 'checking'
        | 'current'
        | 'unreachable'
        | 'available'
        | 'permission'
        | 'downloading'
        | 'denied'
        | 'failed'
        | 'invalid'
    version?: string
    notes?: string
    needsPermission?: boolean
}

export const androidUpdate = shallowRef<UpdateState>()
export const showUpdate = ref(false)
let channel: MessagePort | undefined
let manual = false

export function checkForUpdates() {
    manual = true
    channel?.postMessage('check-update')
}

export function dismissUpdate() {
    showUpdate.value = false
    channel?.postMessage('dismiss-update')
}

export function installUpdate() {
    channel?.postMessage('install-update')
}

export function bindAndroidWindow() {
    // The Activity transfers a fresh port on each document load, scoped to our HTTPS origin.
    const { palette, isDark } = useTheme()
    let stopWatching = () => {}
    window.addEventListener('message', (event) => {
        if (event.source || event.data !== 'termorize' || !event.ports[0]) return
        const port = event.ports[0]
        channel = port
        port.onmessage = ({ data }) => {
            const update: UpdateState = JSON.parse(data)
            androidUpdate.value = update
            if (update.status === 'checking') return
            showUpdate.value = manual || !['idle', 'unreachable', 'current'].includes(update.status)
            manual = false
        }
        stopWatching()
        stopWatching = watch(
            [palette, isDark],
            () => {
                const rgb = getComputedStyle(document.body).backgroundColor.match(/\d+/g)
                if (rgb?.length === 3) {
                    port.postMessage('#' + rgb.map((value) => Number(value).toString(16).padStart(2, '0')).join(''))
                }
            },
            { immediate: true }
        )
    })

    // Dismiss the topmost overlay through the same handlers used by a physical keyboard.
    window.addEventListener('android-back', (event) => {
        const overlay = document.querySelector<HTMLElement>('[role="menu"], [role="dialog"], [role="listbox"]')
        if (!overlay) return
        event.preventDefault()
        if (overlay.closest('.idiom-hint')) {
            overlay.querySelector('button')?.click()
            return
        }
        const target = overlay.getAttribute('role') === 'menu' ? overlay : document.activeElement || overlay
        target.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    })
}
