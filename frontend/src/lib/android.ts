import { watch } from 'vue'
import { useTheme } from '@/composables/useTheme'

export const isAndroid = import.meta.env.MODE === 'android'

export function bindAndroidWindow() {
    // The Activity transfers a fresh port on each document load, scoped to our HTTPS origin.
    const { palette, isDark } = useTheme()
    let stopWatching = () => {}
    window.addEventListener('message', (event) => {
        if (event.data !== 'system-bars' || !event.ports[0]) return
        const port = event.ports[0]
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
