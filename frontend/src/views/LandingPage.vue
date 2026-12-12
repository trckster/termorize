<script setup lang="ts">
import { inAppWindow } from '@/lib/pwa'
import { useI18n } from '@/composables/useI18n'
import { Button } from '@/components/ui/button'
import InstallApp from '@/components/InstallApp.vue'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
    ArrowRight,
    BarChart3,
    BookmarkCheck,
    Check,
    Clock3,
    EllipsisVertical,
    ExternalLink,
    Languages,
    Play,
    Search,
    Send,
    X,
} from '@lucide/vue'
import { useAuthStore } from '@/stores/auth'
import { getTelegramWebAppInitData, isTelegramWebApp } from '@/lib/telegram'
import { clearPostAuthPath } from '@/lib/postAuthRedirect'

type ActionSource =
    | 'telegram-auto'
    | 'guest-nav'
    | 'guest-hero'
    | 'telegram-hero'
    | 'telegram-panel'
    | 'guest-closing'
    | 'telegram-closing'

const { t } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

const isTelegramLoading = ref(false)
const isGuestLoading = ref(false)
const isLoading = computed(() => isTelegramLoading.value || isGuestLoading.value)
const error = ref<string | null>(null)
const isInsideTelegram = isTelegramWebApp()
const activeAction = ref<ActionSource | null>(null)
const telegramLoadingLabel = computed(() => (isInsideTelegram ? 'Signing in...' : 'Redirecting...'))
const actionStatus = computed(() => {
    if (isGuestLoading.value) return 'Preparing your practice...'
    if (isTelegramLoading.value) return telegramLoadingLabel.value
    return ''
})

const isActionBusy = (source: ActionSource) => activeAction.value === source && isLoading.value

const originalTitle = document.title

onMounted(() => {
    document.title = inAppWindow.value ? 'Termorize' : 'Termorize: Remember the words you look up'

    const initData = getTelegramWebAppInitData()
    if (initData) {
        void startTelegramLogin('telegram-auto')
    }
})

onBeforeUnmount(() => {
    document.title = originalTitle
})

const startTelegramLogin = async (source: ActionSource) => {
    if (isLoading.value) return

    try {
        clearPostAuthPath()
        error.value = null
        activeAction.value = source
        isTelegramLoading.value = true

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
        isTelegramLoading.value = false
        activeAction.value = null
    }
}

const tryWithoutRegistration = async (source: ActionSource) => {
    if (isLoading.value) return

    try {
        error.value = null
        activeAction.value = source
        isGuestLoading.value = true
        await authStore.continueAsGuest()
        await router.replace({ name: 'translation' })
    } catch (err) {
        error.value = getErrorMessage(err, t.value.collectionPreviewGuestError)
        isGuestLoading.value = false
        activeAction.value = null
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
    <main v-if="inAppWindow" class="grid min-h-screen place-items-center px-6 py-12">
        <div class="w-full max-w-sm text-center">
            <img class="mx-auto rounded-2xl" src="/icons/termorize-192.png" width="72" height="72" alt="" />
            <h1 class="mt-5 text-3xl font-semibold tracking-tight">Termorize</h1>
            <p class="mx-auto mt-3 max-w-xs text-base leading-6 text-muted-foreground">{{ t.appIntro }}</p>
            <div class="mt-9 grid gap-3">
                <Button class="min-h-12" :disabled="isLoading" @click="startTelegramLogin('telegram-hero')">
                    <Send aria-hidden="true" />
                    {{ isTelegramLoading ? t.telegramLoginButtonRedirecting : t.telegramLoginButtonVia }}
                </Button>
                <Button
                    variant="outline"
                    class="min-h-12"
                    :disabled="isLoading"
                    @click="tryWithoutRegistration('guest-hero')"
                >
                    {{ isGuestLoading ? t.appGuestLoading : t.collectionPreviewTryGuest }}
                </Button>
            </div>
            <p class="mt-4 text-sm leading-5 text-muted-foreground">{{ t.appGuestNote }}</p>
            <p v-if="error" role="alert" class="mt-4 text-sm text-destructive">{{ error }}</p>
        </div>
    </main>
    <div v-else class="landing-view">
        <svg width="0" height="0" aria-hidden="true" style="position: absolute">
            <defs>
                <linearGradient id="brandGrad" x1="0" y1="0" x2="1" y2="1">
                    <stop offset="0" stop-color="oklch(0.68 0.16 152)" />
                    <stop offset="1" stop-color="oklch(0.46 0.13 152)" />
                </linearGradient>
            </defs>
        </svg>

        <nav class="landing-nav pt-safe" aria-label="Primary navigation">
            <div class="landing-wrap nav-inner">
                <a class="brand" href="#top" aria-label="Termorize home">
                    <span class="brand-mark" aria-hidden="true">
                        <svg viewBox="0 0 64 64" fill="none">
                            <rect x="2" y="2" width="60" height="60" rx="17" fill="url(#brandGrad)" />
                            <g stroke="#06140c" stroke-width="6.2" stroke-linecap="round">
                                <g opacity="0.22" transform="translate(7 7)">
                                    <path d="M20 23h24M32 23v23" />
                                </g>
                                <g opacity="0.45" transform="translate(3.5 3.5)">
                                    <path d="M20 23h24M32 23v23" />
                                </g>
                                <path d="M20 23h24M32 23v23" />
                            </g>
                        </svg>
                    </span>
                    <span>Termorize</span>
                </a>

                <div class="nav-links">
                    <a href="#how">How it works</a>
                    <a href="#termoclip">TermoClip</a>
                    <a href="#telegram">Telegram</a>
                </div>

                <button
                    class="button button-primary nav-button"
                    type="button"
                    :disabled="isLoading"
                    :aria-busy="isActionBusy('guest-nav')"
                    @click="tryWithoutRegistration('guest-nav')"
                >
                    <span class="nav-label-full">{{ isActionBusy('guest-nav') ? 'Preparing...' : 'Just Try' }}</span>
                    <span class="nav-label-short">{{ isActionBusy('guest-nav') ? 'Loading...' : 'Just Try' }}</span>
                    <ArrowRight aria-hidden="true" />
                </button>
            </div>
        </nav>

        <p class="sr-only" role="status" aria-live="polite">{{ actionStatus }}</p>

        <div v-if="error" class="login-error" role="alert" aria-live="assertive">
            <span>{{ error }}</span>
            <button type="button" aria-label="Dismiss error" @click="error = null">
                <X aria-hidden="true" />
            </button>
        </div>

        <main>
            <header id="top" class="hero">
                <div class="landing-wrap">
                    <div class="hero-intro">
                        <h1>Remember more of the words you look up.</h1>

                        <div class="hero-pitch">
                            <p>
                                Translate and save new words. Discover a new idiom each day, refreshed daily in your
                                learning language. Get idioms and vocabulary practice through Telegram.
                            </p>

                            <div class="hero-actions">
                                <button
                                    class="button button-primary button-large"
                                    type="button"
                                    :disabled="isLoading"
                                    :aria-busy="isActionBusy('guest-hero')"
                                    @click="tryWithoutRegistration('guest-hero')"
                                >
                                    <Play aria-hidden="true" />
                                    <span v-if="isActionBusy('guest-hero')">Preparing your practice...</span>
                                    <span v-else>Just Try</span>
                                </button>
                                <button
                                    class="button button-telegram button-large"
                                    type="button"
                                    :disabled="isLoading"
                                    :aria-busy="isActionBusy('telegram-hero')"
                                    @click="startTelegramLogin('telegram-hero')"
                                >
                                    <Send aria-hidden="true" />
                                    <span v-if="isActionBusy('telegram-hero')">{{ telegramLoadingLabel }}</span>
                                    <span v-else>Sign in with Telegram</span>
                                </button>
                            </div>
                            <InstallApp class="mt-4" />
                            <a class="hero-extension-link" href="#termoclip">
                                Meet TermoClip, your browser companion <ArrowRight aria-hidden="true" />
                            </a>
                        </div>
                    </div>

                    <div class="product-showcase">
                        <div class="app-frame">
                            <div class="app-frame-bar">
                                <span class="live-dot" aria-hidden="true"></span>
                                <span>Termorize web app</span>
                                <span class="app-frame-view">Translation</span>
                            </div>

                            <a
                                class="app-preview"
                                href="/images/daily-idiom-translation.png"
                                target="_blank"
                                rel="noopener noreferrer"
                                aria-label="View the current translator and idiom of the day at full size (opens in a new tab)"
                            >
                                <img
                                    src="/images/daily-idiom-translation.png"
                                    alt="Termorize: break the ice translated into Russian, with the daily idiom, its meaning and Translate action below"
                                    width="1280"
                                    height="1009"
                                    fetchpriority="high"
                                />
                                <span class="termoclip-image-action">
                                    View full size <ExternalLink aria-hidden="true" />
                                </span>
                            </a>

                            <div class="preview-flow" aria-label="Learning flow">
                                <div class="preview-step">
                                    <Languages aria-hidden="true" />
                                    <span><strong>Translate</strong> in your language pair</span>
                                </div>
                                <div class="preview-step">
                                    <BookmarkCheck aria-hidden="true" />
                                    <span><strong>Save</strong> it to your vocabulary</span>
                                </div>
                                <div class="preview-step">
                                    <Play aria-hidden="true" />
                                    <span><strong>Practice</strong> when it is due</span>
                                </div>
                            </div>
                        </div>

                        <aside class="telegram-note" aria-label="Optional daily Telegram delivery">
                            <span class="telegram-note-icon" aria-hidden="true"><Send /></span>
                            <span class="telegram-note-copy">
                                <strong>Sent automatically</strong>
                                <span>Daily idioms and exercises</span>
                            </span>
                            <ArrowRight aria-hidden="true" />
                        </aside>
                    </div>
                </div>
            </header>

            <section id="how" class="learning-loop">
                <div class="landing-wrap">
                    <div class="section-intro">
                        <h2>A short path from lookup to recall.</h2>
                        <p>
                            Termorize keeps the useful parts of vocabulary learning together, so every saved word has a
                            clear next step.
                        </p>
                    </div>

                    <div class="loop-layout">
                        <ol class="loop-steps">
                            <li>
                                <span class="step-icon"><Search aria-hidden="true" /></span>
                                <div>
                                    <h3>Capture it while it is fresh.</h3>
                                    <p>
                                        Translate a word or today’s idiom, then save its meaning to your vocabulary in
                                        one shortcut.
                                    </p>
                                </div>
                            </li>
                            <li>
                                <span class="step-icon"><Send aria-hidden="true" /></span>
                                <div>
                                    <h3>Let practice come to you.</h3>
                                    <p>
                                        Turn on daily delivery, and Telegram automatically sends exercises from your
                                        saved vocabulary.
                                    </p>
                                </div>
                            </li>
                            <li>
                                <span class="step-icon"><BarChart3 aria-hidden="true" /></span>
                                <div>
                                    <h3>See what needs another pass.</h3>
                                    <p>Progress stays attached to each word, keeping your next review focused.</p>
                                </div>
                            </li>
                        </ol>

                        <div class="memory-panel" aria-label="English to Russian vocabulary progress example">
                            <div class="memory-panel-head">
                                <div>
                                    <span>Vocabulary</span>
                                    <strong>Saved words</strong>
                                </div>
                                <span class="search-control"><Search aria-hidden="true" /> Search</span>
                            </div>

                            <div class="word-list">
                                <div class="word-row">
                                    <div class="word-pair">
                                        <strong>memory</strong>
                                        <span class="word-arrow" aria-hidden="true"><ArrowRight /></span>
                                        <span lang="ru">память</span>
                                    </div>
                                    <div class="word-state">
                                        <div class="state-label"><span>Learning</span><strong>67%</strong></div>
                                        <span
                                            class="progress-track"
                                            role="progressbar"
                                            aria-label="Memory learning progress"
                                            aria-valuemin="0"
                                            aria-valuemax="100"
                                            aria-valuenow="67"
                                            ><span style="width: 67%"></span
                                        ></span>
                                    </div>
                                </div>
                                <div class="word-row">
                                    <div class="word-pair">
                                        <strong>curiosity</strong>
                                        <span class="word-arrow" aria-hidden="true"><ArrowRight /></span>
                                        <span lang="ru">любопытство</span>
                                    </div>
                                    <div class="word-state">
                                        <div class="state-label"><span>Learning</span><strong>31%</strong></div>
                                        <span
                                            class="progress-track"
                                            role="progressbar"
                                            aria-label="Curiosity learning progress"
                                            aria-valuemin="0"
                                            aria-valuemax="100"
                                            aria-valuenow="31"
                                            ><span style="width: 31%"></span
                                        ></span>
                                    </div>
                                </div>
                                <div class="word-row">
                                    <div class="word-pair">
                                        <strong>courage</strong>
                                        <span class="word-arrow" aria-hidden="true"><ArrowRight /></span>
                                        <span lang="ru">смелость</span>
                                    </div>
                                    <div class="word-state">
                                        <div class="state-label"><span>Learning</span><strong>94%</strong></div>
                                        <span
                                            class="progress-track"
                                            role="progressbar"
                                            aria-label="Courage learning progress"
                                            aria-valuemin="0"
                                            aria-valuemax="100"
                                            aria-valuenow="94"
                                            ><span style="width: 94%"></span
                                        ></span>
                                    </div>
                                </div>
                            </div>

                            <div class="memory-panel-foot">
                                <span><BookmarkCheck aria-hidden="true" /> Personal vocabulary</span>
                                <span><BarChart3 aria-hidden="true" /> Progress per word</span>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            <section id="termoclip" class="termoclip-section" aria-labelledby="termoclip-heading">
                <div class="landing-wrap">
                    <div class="section-intro termoclip-intro">
                        <h2 id="termoclip-heading">Meet TermoClip.<br />Keep reading.<br />Keep the word.</h2>
                        <div class="termoclip-copy">
                            <p>
                                Termorize’s Chrome extension turns words you find across the web into vocabulary you can
                                practice. Select a word, translate it where you are, and save it for later.
                            </p>
                            <a
                                class="button button-primary button-large"
                                href="https://chromewebstore.google.com/detail/ogbkndgbmlapmgdpkiikfefjjeacdmie"
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                Get TermoClip for Chrome <ArrowRight aria-hidden="true" />
                                <span class="sr-only">(opens in a new tab)</span>
                            </a>
                            <p class="termoclip-install-note">
                                For desktop Chrome. Sign in to Termorize or choose Just Try to start saving words.
                            </p>
                        </div>
                    </div>

                    <div class="termoclip-gallery">
                        <figure class="termoclip-shot termoclip-shot-page">
                            <a
                                class="termoclip-image-link"
                                href="/images/termoclip/selection.png"
                                target="_blank"
                                rel="noopener noreferrer"
                                aria-label="View full size: TermoClip on-page translation screenshot (opens in a new tab)"
                            >
                                <img
                                    src="/images/termoclip/selection.png"
                                    alt="TermoClip translating the selected word passeggiata to stroll beside an article, with editable fields and a Save to vocabulary button."
                                    width="1120"
                                    height="800"
                                    loading="lazy"
                                    decoding="async"
                                />
                                <span class="termoclip-image-action">
                                    View full size <ExternalLink aria-hidden="true" />
                                </span>
                            </a>
                            <figcaption>
                                <h3>A new word, without a new tab.</h3>
                                <p>
                                    Select text and press <kbd>Alt</kbd> + <kbd>T</kbd>. Review the translation right on
                                    the page.
                                </p>
                            </figcaption>
                        </figure>
                        <figure class="termoclip-shot termoclip-shot-popup">
                            <a
                                class="termoclip-image-link"
                                href="/images/termoclip/popup-saved.png"
                                target="_blank"
                                rel="noopener noreferrer"
                                aria-label="View full size: TermoClip popup screenshot (opens in a new tab)"
                            >
                                <img
                                    src="/images/termoclip/popup-saved.png"
                                    alt="TermoClip’s toolbar popup showing passeggiata translated to stroll and confirmation that it was saved to your Termorize vocabulary."
                                    width="780"
                                    height="1280"
                                    loading="lazy"
                                    decoding="async"
                                />
                                <span class="termoclip-image-action">
                                    View full size <ExternalLink aria-hidden="true" />
                                </span>
                            </a>
                            <figcaption>
                                <h3>Found it. Saved it. Practice it.</h3>
                                <p>
                                    Prefer the toolbar? Open TermoClip, edit either field, and save to your Termorize
                                    vocabulary.
                                </p>
                            </figcaption>
                        </figure>
                    </div>

                    <ul class="termoclip-details" aria-label="More about TermoClip">
                        <li><Check aria-hidden="true" />10 languages</li>
                        <li><Check aria-hidden="true" />Works across ordinary web pages</li>
                        <li><Check aria-hidden="true" />Also saves directly from Google Translate</li>
                    </ul>
                </div>
            </section>

            <section id="telegram" class="telegram-section">
                <div class="landing-wrap">
                    <div class="telegram-panel">
                        <div class="telegram-copy">
                            <h2>Your daily practice, delivered in Telegram.</h2>
                            <p>
                                Choose how many exercises you want each day and the time windows that suit you.
                                Termorize picks from your saved vocabulary and sends each exercise separately at a
                                random time within those windows.
                            </p>

                            <p>
                                Want a daily idiom too? Turn it on in Settings and the bot sends your idiom of the day
                                at 11:00 in your timezone. Tap “Add to vocabulary” to save it with a translation of its
                                meaning.
                            </p>

                            <ul class="telegram-facts">
                                <li><Clock3 aria-hidden="true" /> Random times in your schedule</li>
                                <li><BookmarkCheck aria-hidden="true" /> 1–100 exercises each day</li>
                                <li><Send aria-hidden="true" /> From your saved vocabulary</li>
                            </ul>

                            <button
                                class="button button-telegram button-large"
                                type="button"
                                :disabled="isLoading"
                                :aria-busy="isActionBusy('telegram-panel')"
                                @click="startTelegramLogin('telegram-panel')"
                            >
                                <Send aria-hidden="true" />
                                <span v-if="isActionBusy('telegram-panel')">{{ telegramLoadingLabel }}</span>
                                <span v-else>Sign in with Telegram</span>
                            </button>
                        </div>

                        <div class="telegram-demo" role="group" aria-label="Telegram exercise preview">
                            <div class="chat-head">
                                <a
                                    class="chat-profile"
                                    href="https://t.me/termorize_bot"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    aria-label="Open @termorize_bot on Telegram (opens in a new tab)"
                                >
                                    <span class="chat-avatar" aria-hidden="true">
                                        <img src="/favicon.svg" alt="" width="39" height="39" />
                                    </span>
                                    <span class="chat-identity">
                                        <strong>Termorize</strong>
                                        <small>@termorize_bot</small>
                                    </span>
                                </a>
                                <EllipsisVertical class="chat-menu" aria-hidden="true" />
                            </div>
                            <div class="chat-body">
                                <div class="chat-bubble">
                                    <p class="exercise-prompt">
                                        Translate word <strong>whisper</strong> to <span>🇷🇺 Russian</span>
                                    </p>
                                    <span class="exercise-instruction">Choose one of the options below.</span>
                                    <div class="exercise-options">
                                        <span class="exercise-option" lang="ru">голос</span>
                                        <span class="exercise-option" lang="ru">шёпот</span>
                                        <span class="exercise-option" lang="ru">ветер</span>
                                        <span class="exercise-option" lang="ru">тишина</span>
                                    </div>
                                    <span class="message-time">now</span>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            <section class="closing-section">
                <div class="landing-wrap closing-inner">
                    <h2>Make the next word stick.</h2>
                    <div class="closing-actions">
                        <button
                            class="button button-primary button-large"
                            type="button"
                            :disabled="isLoading"
                            :aria-busy="isActionBusy('guest-closing')"
                            @click="tryWithoutRegistration('guest-closing')"
                        >
                            <Play aria-hidden="true" />
                            <span v-if="isActionBusy('guest-closing')">Preparing your practice...</span>
                            <span v-else>Just Try</span>
                        </button>
                        <button
                            class="button button-telegram button-large"
                            type="button"
                            :disabled="isLoading"
                            :aria-busy="isActionBusy('telegram-closing')"
                            @click="startTelegramLogin('telegram-closing')"
                        >
                            <Send aria-hidden="true" />
                            <span v-if="isActionBusy('telegram-closing')">{{ telegramLoadingLabel }}</span>
                            <span v-else>Sign in with Telegram</span>
                        </button>
                    </div>
                </div>
            </section>
        </main>

        <footer class="landing-footer">
            <div class="landing-wrap footer-inner">
                <a class="brand" href="#top" aria-label="Termorize — back to top">
                    <span class="brand-mark" aria-hidden="true">
                        <svg viewBox="0 0 64 64" fill="none">
                            <rect x="2" y="2" width="60" height="60" rx="17" fill="url(#brandGrad)" />
                            <g stroke="#06140c" stroke-width="6.2" stroke-linecap="round">
                                <g opacity="0.22" transform="translate(7 7)">
                                    <path d="M20 23h24M32 23v23" />
                                </g>
                                <g opacity="0.45" transform="translate(3.5 3.5)">
                                    <path d="M20 23h24M32 23v23" />
                                </g>
                                <path d="M20 23h24M32 23v23" />
                            </g>
                        </svg>
                    </span>
                    <span>Termorize</span>
                </a>
                <div class="footer-meta">
                    <a class="footer-link" href="/extension-privacy.html">Extension privacy</a>
                    <span class="footer-note">© 2026 · Vocabulary exercises, delivered daily</span>
                </div>
            </div>
        </footer>
    </div>
</template>

<style src="../assets/landing.css"></style>
