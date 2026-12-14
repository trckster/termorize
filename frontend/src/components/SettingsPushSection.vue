<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useI18n } from '@/composables/useI18n'
import { checkPush, disconnectPush, enablePush, supportsPush, testPush } from '@/lib/push'
import { inAppWindow, installOS } from '@/lib/pwa'
import { isTelegramWebApp } from '@/lib/telegram'

const props = defineProps<{ publicKey: string }>()
const { t } = useI18n()
const supported = supportsPush()
const needsInstall = installOS === 'iOS' && !inAppWindow.value && !isTelegramWebApp() && window.top === window
const denied = ref(supported && Notification.permission === 'denied')
const worker = shallowRef<ServiceWorkerRegistration>()
const description = computed(() => {
    if (accountChanged.value) return t.value.pushAccountChanged
    if (needsInstall) return t.value.pushInstall
    if (denied.value) return t.value.pushBlocked
    return subscription.value ? t.value.pushEnabled : t.value.pushDescription
})
const subscription = shallowRef<PushSubscription | null>(null)
const busy = ref(false)
const accountChanged = ref(false)
const reload = () => window.location.reload()
const message = ref('')

async function run(action: 'check' | 'enable' | 'disable' | 'test') {
    busy.value = true
    message.value = ''
    try {
        if (action === 'check') {
            await navigator.serviceWorker.register('/sw.js')
            const registration = await navigator.serviceWorker.ready
            subscription.value = await checkPush(props.publicKey)
            worker.value = registration
        } else if (action === 'enable' && worker.value) {
            subscription.value = await enablePush(worker.value, props.publicKey)
        } else if (action === 'disable' && subscription.value) {
            await disconnectPush(subscription.value)
            subscription.value = null
        } else if (subscription.value) {
            await testPush(subscription.value)
            message.value = t.value.pushSent
        }
    } catch (error) {
        const status = (error as { status?: number }).status
        if (status === 412) {
            accountChanged.value = true
            return
        }
        if (action === 'disable') {
            subscription.value = await checkPush().catch(() => null)
        }
        if (error instanceof DOMException && error.name === 'NotAllowedError') {
            message.value = t.value.pushNotAllowed
        } else if (status === 410) {
            await subscription.value?.unsubscribe().catch(() => {})
            subscription.value = null
            message.value = t.value.pushExpired
        } else {
            message.value = status === 429 ? t.value.pushCooldown : t.value.pushError
        }
    } finally {
        denied.value = Notification.permission === 'denied'
        busy.value = false
    }
}

onMounted(() => {
    if (supported && !needsInstall) void run('check')
})
</script>

<template>
    <Card v-if="supported || needsInstall" :aria-busy="busy">
        <CardHeader>
            <CardTitle>{{ t.pushTitle }}</CardTitle>
            <CardDescription>{{ description }}</CardDescription>
        </CardHeader>
        <CardContent v-if="!needsInstall && (!denied || subscription)" class="space-y-2">
            <div class="flex flex-wrap gap-2">
                <Button v-if="accountChanged" variant="outline" @click="reload">{{ t.pushReload }}</Button>
                <Button v-else-if="!worker && !busy" variant="outline" @click="run('check')">{{ t.pushRetry }}</Button>
                <template v-else-if="subscription">
                    <Button
                        v-if="!denied"
                        class="h-auto min-h-11 whitespace-normal"
                        :disabled="busy"
                        @click="run('test')"
                        >{{ t.pushTest }}</Button
                    >
                    <Button variant="outline" :disabled="busy" @click="run('disable')">{{ t.pushDisable }}</Button>
                </template>
                <Button v-else :disabled="busy" @click="run('enable')">{{ t.pushEnable }}</Button>
            </div>
            <p role="status" class="text-sm text-muted-foreground">{{ message }}</p>
        </CardContent>
    </Card>
</template>
