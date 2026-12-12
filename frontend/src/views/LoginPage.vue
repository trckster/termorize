<script setup lang="ts">
import { isAndroid } from '@/lib/android'
import { onMounted, ref } from 'vue'
import { BarChart3, BookOpen, Languages, Send } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import TelegramLogin from '@/components/TelegramLogin.vue'
import { getTelegramWebAppInitData, isTelegramWebApp } from '@/lib/telegram'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from '@/composables/useI18n'
import { clearPostAuthPath } from '@/lib/postAuthRedirect'

const router = useRouter()
const authStore = useAuthStore()
const { t } = useI18n()
const error = ref<string | null>(null)
const isLoading = ref(false)
const isGuestLoading = ref(false)
const isInsideTelegram = isTelegramWebApp()
const featureItems = [
    {
        key: 'translate',
        titleKey: 'loginFeatureTranslateTitle' as const,
        descriptionKey: 'loginFeatureTranslateDescription' as const,
        icon: Languages,
    },
    {
        key: 'vocabulary',
        titleKey: 'loginFeatureVocabularyTitle' as const,
        descriptionKey: 'loginFeatureVocabularyDescription' as const,
        icon: BookOpen,
    },
    {
        key: 'practice',
        titleKey: 'loginFeaturePracticeTitle' as const,
        descriptionKey: 'loginFeaturePracticeDescription' as const,
        icon: BarChart3,
    },
    {
        key: 'telegram',
        titleKey: 'loginFeatureTelegramTitle' as const,
        descriptionKey: 'loginFeatureTelegramDescription' as const,
        icon: Send,
    },
]

onMounted(() => {
    if (getTelegramWebAppInitData()) {
        void startTelegramLogin()
    }
})

const tryAsGuest = async () => {
    error.value = null
    isGuestLoading.value = true
    try {
        await authStore.continueAsGuest()
        await router.replace({ name: 'translation' })
    } catch (err) {
        error.value = getErrorMessage(err, t.value.collectionPreviewGuestError)
    } finally {
        isGuestLoading.value = false
    }
}

const startTelegramLogin = async () => {
    if (isLoading.value) {
        return
    }

    try {
        clearPostAuthPath()
        error.value = null
        isLoading.value = true

        const initData = getTelegramWebAppInitData()
        if (initData) {
            await authStore.completeTelegramLogin({ init_data: initData })
            await router.replace({ name: 'translation' })
            return
        }

        const authUrl = await authStore.startTelegramLogin()
        window.location.assign(authUrl)
    } catch (err) {
        error.value = getErrorMessage(err, t.value.loginStartError)
        isLoading.value = false
    }
}

function getErrorMessage(err: unknown, fallback: string): string {
    if (err instanceof Error) {
        return err.message
    }

    if (typeof err === 'object' && err !== null && 'body' in err) {
        const body = (err as { body?: { error?: string; details?: string; message?: string } }).body
        return body?.details || body?.error || body?.message || fallback
    }

    return fallback
}
</script>

<template>
    <main v-if="isAndroid" class="mx-auto flex min-h-screen max-w-sm flex-col justify-center px-6 py-10 text-center">
        <img src="/favicon.svg" alt="" class="mx-auto size-20" />
        <h1 class="mt-4 text-4xl font-semibold tracking-tight">Termorize</h1>
        <p class="mt-3 text-base leading-6 text-muted-foreground">{{ t.androidLoginDescription }}</p>
        <Button class="mt-10 min-h-12" :disabled="isLoading || isGuestLoading" @click="startTelegramLogin">
            <Send />
            {{ isLoading ? t.telegramLoginButtonRedirecting : t.telegramLoginButtonVia }}
        </Button>
        <Button variant="outline" class="mt-3 min-h-12" :disabled="isLoading || isGuestLoading" @click="tryAsGuest">
            {{ isGuestLoading ? t.androidGuestLoading : t.collectionPreviewTryGuest }}
        </Button>
        <p class="mt-4 text-sm leading-5 text-muted-foreground">{{ t.androidGuestNote }}</p>
        <p v-if="error" role="alert" class="mt-4 text-sm text-destructive">{{ error }}</p>
    </main>
    <div v-else class="min-h-screen bg-background px-4 py-6 sm:px-6 sm:py-10 lg:px-8">
        <div
            class="mx-auto grid min-h-[calc(100vh-5rem)] max-w-6xl items-center gap-8 lg:grid-cols-[minmax(0,1fr)_26rem]"
        >
            <section class="space-y-6">
                <div class="space-y-4">
                    <p class="text-sm font-medium uppercase tracking-[0.25em] text-primary/80">{{ t.loginEyebrow }}</p>
                    <div class="space-y-3">
                        <h1 class="max-w-3xl text-3xl font-semibold tracking-tight text-foreground sm:text-5xl">
                            {{ t.loginHeroTitle }}
                        </h1>
                        <p class="max-w-2xl text-base text-muted-foreground sm:text-lg">
                            {{ t.loginHeroDescription }}
                        </p>
                    </div>
                </div>

                <div
                    class="divide-y divide-border border-y border-border sm:grid sm:grid-cols-2 sm:gap-4 sm:divide-y-0 sm:border-0"
                >
                    <article
                        v-for="item in featureItems"
                        :key="item.key"
                        class="py-4 sm:rounded-xl sm:border sm:border-border sm:bg-card sm:p-5 sm:shadow-sm"
                    >
                        <div
                            class="mb-3 flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10 text-primary sm:mb-4 sm:h-11 sm:w-11"
                        >
                            <component :is="item.icon" class="h-5 w-5" />
                        </div>
                        <h2 class="text-base font-semibold text-foreground">{{ t[item.titleKey] }}</h2>
                        <p class="mt-2 text-sm leading-6 text-muted-foreground">{{ t[item.descriptionKey] }}</p>
                    </article>
                </div>
            </section>

            <Card class="order-first w-full border-border bg-card shadow-md lg:order-none">
                <CardHeader class="space-y-3 text-center">
                    <CardTitle class="text-2xl font-bold text-foreground">{{ t.loginTitle }}</CardTitle>
                    <CardDescription class="text-muted-foreground">
                        {{ t.loginDescription }}
                    </CardDescription>
                </CardHeader>
                <CardContent class="flex flex-col items-center gap-4 pt-2">
                    <div class="rounded-lg border border-border bg-muted/30 px-4 py-3 text-sm text-muted-foreground">
                        {{ t.loginCardNote }}
                    </div>
                    <TelegramLogin
                        class="mt-4"
                        :loading="isLoading"
                        :inside-telegram="isInsideTelegram"
                        @start="startTelegramLogin"
                    />
                    <div v-if="error" class="text-center text-sm text-destructive">{{ error }}</div>
                </CardContent>
            </Card>
        </div>
    </div>
</template>
