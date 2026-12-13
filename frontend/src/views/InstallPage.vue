<script setup lang="ts">
import InstallApp from '@/components/InstallApp.vue'
import { isTelegramWebApp } from '@/lib/telegram'
import { useI18n } from '@/composables/useI18n'
import { inAppWindow, installed, installMethod } from '@/lib/pwa'

const { t, locale } = useI18n(navigator.language.split('-')[0])
</script>

<template>
    <main class="mx-auto max-w-lg space-y-5 px-6 py-12" :lang="locale">
        <h1 class="text-2xl font-bold">Termorize</h1>
        <p v-if="installed || inAppWindow" role="status">{{ t.installDone }}</p>
        <template v-else>
            <InstallApp show-steps />
            <p v-if="!installMethod && !isTelegramWebApp()">{{ t.installUnavailable }}</p>
            <p class="text-sm leading-6 text-muted-foreground">{{ t.installBrowserHint }}</p>
        </template>
        <RouterLink class="inline-flex min-h-11 items-center text-sm underline" to="/">{{
            t.installContinue
        }}</RouterLink>
    </main>
</template>
