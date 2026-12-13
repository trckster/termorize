<script setup lang="ts">
import { ref, watch } from 'vue'
import { isTelegramWebApp } from '@/lib/telegram'
import { ExternalLink, Download, ChevronUp, Share } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { useI18n } from '@/composables/useI18n'
import { installMethod, requestInstall } from '@/lib/pwa'

const { t, locale } = useI18n(navigator.language.split('-')[0])
const props = defineProps<{ showSteps?: boolean; hintLabel?: string }>()
const emit = defineEmits<{ promptFinished: [] }>()
const telegram = isTelegramWebApp()
const installUrl = new URL('/install', window.location.origin).href
function openBrowser(event: MouseEvent) {
    const app = window.Telegram?.WebApp
    if (!app?.openLink) return
    try {
        app.openLink(installUrl)
        event.preventDefault()
    } catch {
        // Leave the native link active for older clients.
    }
}
const expanded = ref(!!props.showSteps && !!installMethod.value && installMethod.value !== 'prompt')
watch(installMethod, () => {
    expanded.value = false
})

async function install() {
    if (installMethod.value !== 'prompt') {
        expanded.value = !expanded.value
        return
    }
    try {
        await requestInstall()
        emit('promptFinished')
    } catch {
        expanded.value = true
    }
}
</script>

<template>
    <div v-if="telegram" :lang="locale">
        <a
            :href="installUrl"
            target="_blank"
            rel="noopener noreferrer"
            :class="{ 'w-[calc(100%-2.75rem)] text-left': hintLabel }"
            class="inline-flex min-h-11 items-center gap-2 text-sm font-semibold hover:underline"
            @click="openBrowser"
        >
            <img src="/icons/termorize-192.png" width="26" height="26" alt="" class="rounded-[7px]" />
            {{ hintLabel || t.installExternal }}
            <ExternalLink class="size-4" aria-hidden="true" />
        </a>
    </div>
    <div v-else-if="installMethod || expanded" :lang="locale">
        <button
            v-if="installMethod"
            type="button"
            :class="{ 'w-[calc(100%-2.75rem)] text-left': hintLabel }"
            class="inline-flex min-h-11 items-center gap-2.5 rounded-md text-foreground hover:underline underline-offset-4 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            :aria-expanded="installMethod === 'prompt' ? undefined : expanded"
            @click="install"
        >
            <img src="/icons/termorize-192.png" width="26" height="26" alt="" class="rounded-[7px]" />
            <span class="text-sm font-semibold">{{ hintLabel || t.installApp }}</span>
            <component :is="expanded ? ChevronUp : Download" class="size-4 text-muted-foreground" aria-hidden="true" />
        </button>
        <div v-if="expanded" class="max-w-prose py-1 text-sm leading-6">
            <template v-if="installMethod && installMethod !== 'prompt'">
                <ol class="install-steps space-y-1">
                    <li v-for="(step, index) in t.installSteps[installMethod]" :key="step">
                        <Share
                            v-if="installMethod === 'ios' && index === 0"
                            class="mr-1 inline size-4 align-text-bottom"
                            aria-hidden="true"
                        />
                        {{ step }}
                    </li>
                </ol>
                <details>
                    <summary
                        class="w-fit cursor-pointer rounded-sm py-2.5 font-medium text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                        {{ t.installMissing }}
                    </summary>
                    <p class="text-muted-foreground">
                        {{ installMethod === 'ios' ? t.installIosHelp : t.installAndroidHelp }}
                    </p>
                </details>
            </template>
            <template v-else>
                <p role="status" class="text-muted-foreground">{{ t.installFailed }}</p>
                <Button v-if="!hintLabel" type="button" variant="link" class="px-0" @click="expanded = false">
                    {{ t.close }}
                </Button>
            </template>
        </div>
    </div>
</template>

<style scoped>
.install-steps {
    list-style: decimal;
    padding-inline-start: 1.4rem;
}

.install-steps li::marker {
    color: hsl(var(--muted-foreground));
    font-weight: 600;
}
</style>
