<script setup lang="ts">
import { ref, watch } from 'vue'
import { Download, ChevronUp } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { useI18n } from '@/composables/useI18n'
import { installMethod, requestInstall } from '@/lib/pwa'

const { t } = useI18n()
const expanded = ref(false)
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
    } catch {
        expanded.value = true
    }
}
</script>

<template>
    <div v-if="installMethod || expanded">
        <button
            v-if="installMethod"
            type="button"
            class="inline-flex min-h-11 items-center gap-2.5 rounded-md text-foreground hover:underline underline-offset-4 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            :aria-expanded="installMethod === 'prompt' ? undefined : expanded"
            @click="install"
        >
            <img src="/icons/termorize-192.png" width="26" height="26" alt="" class="rounded-[7px]" />
            <span class="text-sm font-semibold">{{ t.installApp }}</span>
            <component :is="expanded ? ChevronUp : Download" class="size-4 text-muted-foreground" aria-hidden="true" />
        </button>
        <p v-if="expanded" role="status" class="max-w-prose py-1 text-sm leading-6 text-muted-foreground">
            {{
                installMethod === 'ios'
                    ? t.installIos
                    : installMethod === 'android'
                      ? t.installAndroid
                      : t.installFailed
            }}
        </p>
        <Button v-if="!installMethod" type="button" variant="link" class="px-0" @click="expanded = false">
            {{ t.close }}
        </Button>
    </div>
</template>
