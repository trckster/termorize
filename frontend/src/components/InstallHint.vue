<script lang="ts">
const storageKey = 'termorize:install-hint-shown'
let shownThisVisit = false
</script>

<script setup lang="ts">
import { computed, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { DialogRoot, DialogPortal, DialogContent, DialogTitle, DialogClose } from 'reka-ui'
import InstallApp from '@/components/InstallApp.vue'
import { X } from '@lucide/vue'
import { useI18n } from '@/composables/useI18n'
import { installed, installOS, inAppWindow, installMethod, installHintOpen as open } from '@/lib/pwa'
import { isTelegramWebApp } from '@/lib/telegram'

const route = useRoute()
const { t } = useI18n()
const label = computed(() => (installOS ? t.value.installHintTitle.replace('{os}', installOS) : t.value.installApp))
onUnmounted(() => {
    open.value = false
})
const telegram = isTelegramWebApp()
// Settings already includes the installer. A native prompt may arrive after mount.
const eligible = computed(() => route.name !== 'settings' && !inAppWindow.value && !installed.value)

watch(
    [eligible, installMethod],
    ([allowed, method]) => {
        if (!allowed) {
            open.value = false
            return
        }
        if (shownThisVisit || (!method && !telegram)) return
        try {
            if (localStorage.getItem(storageKey)) return
            localStorage.setItem(storageKey, 'true')
        } catch {
            // Keep the one-time behavior within this visit when storage is disabled.
        }
        shownThisVisit = true
        open.value = true
    },
    { immediate: true }
)
</script>

<template>
    <DialogRoot v-model:open="open" :modal="false">
        <DialogPortal>
            <DialogContent
                class="fixed left-1/2 bottom-[calc(5rem+env(safe-area-inset-bottom))] md:bottom-6 z-50 max-h-[calc(100dvh-6rem-env(safe-area-inset-bottom))] w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 overflow-y-auto rounded-xl border border-primary/30 bg-popover pl-4 pr-2 py-2 text-popover-foreground shadow-[0_18px_40px_-16px_hsl(var(--overlay)/0.32),0_2px_6px_-2px_hsl(var(--overlay)/0.1)] install-notice"
                :aria-describedby="undefined"
                @open-auto-focus.prevent
            >
                <DialogTitle class="sr-only">{{ label }}</DialogTitle>
                <InstallApp :hint-label="label" @prompt-finished="open = false" />
                <DialogClose
                    :aria-label="t.close"
                    class="absolute right-2 top-2 flex size-11 items-center justify-center rounded-md text-muted-foreground hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <X class="size-4" aria-hidden="true" />
                </DialogClose>
            </DialogContent>
        </DialogPortal>
    </DialogRoot>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
    .install-notice {
        animation: appear 300ms ease-out;
    }
}
@keyframes appear {
    from {
        opacity: 0;
    }
}
</style>
