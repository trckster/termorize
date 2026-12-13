<script lang="ts">
const storageKey = 'termorize:install-hint-shown'
let shownThisVisit = false
</script>

<script setup lang="ts">
import { computed, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { DialogRoot, DialogPortal, DialogContent, DialogTitle, DialogDescription } from 'reka-ui'
import InstallApp from '@/components/InstallApp.vue'
import { Button } from '@/components/ui/button'
import { useI18n } from '@/composables/useI18n'
import { installed, inAppWindow, installMethod, installHintOpen as open } from '@/lib/pwa'
import { isTelegramWebApp } from '@/lib/telegram'

const route = useRoute()
const { t } = useI18n()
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
                class="fixed left-1/2 top-1/2 z-50 max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-sm -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl border border-primary/30 bg-popover p-4 text-popover-foreground shadow-[0_18px_40px_-16px_hsl(var(--overlay)/0.32),0_2px_6px_-2px_hsl(var(--overlay)/0.1)] install-notice"
                @open-auto-focus.prevent
            >
                <DialogTitle class="text-balance text-[0.9375rem] font-semibold leading-5 tracking-tight">
                    {{ t.installHintTitle }}
                </DialogTitle>
                <DialogDescription class="mt-1.5 text-pretty text-sm leading-[1.4rem] text-muted-foreground">
                    {{ t.installHintBody }}
                </DialogDescription>
                <InstallApp class="mt-2" show-steps hint @prompt-finished="open = false" />
                <div class="mt-3 flex justify-end">
                    <Button size="sm" class="px-4" @click="open = false">{{ t.dailyIdiomHintDismiss }}</Button>
                </div>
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
