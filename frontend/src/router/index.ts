import { createRouter, createWebHistory } from 'vue-router'
import { getTelegramWebAppInitData } from '@/lib/telegram'
import { inAppWindow } from '@/lib/pwa'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
    history: createWebHistory(),
    routes: [
        {
            path: '/install',
            name: 'install',
            component: () => import('@/views/InstallPage.vue'),
        },
        {
            path: '/words/:token',
            name: 'shared-word',
            component: () => import('@/views/SharedWordPage.vue'),
        },
        {
            path: '/',
            name: 'root',
            component: () => import('@/views/RootView.vue'),
        },
        {
            path: '/login',
            name: 'login',
            component: () => import('@/views/LoginPage.vue'),
            meta: { guest: true },
        },
        {
            path: '/login/telegram/callback',
            name: 'telegram-login-callback',
            component: () => import('@/views/TelegramLoginCallbackPage.vue'),
        },
        {
            path: '/collections/join/:shareId',
            name: 'collection-join',
            component: () => import('@/views/CollectionJoinPage.vue'),
        },
        {
            path: '/collections/:id',
            name: 'collection-detail',
            component: () => import('@/views/CollectionRoutePage.vue'),
            meta: { restoreTelegramSession: true },
        },
        {
            path: '/quiz/intro',
            name: 'quiz-intro',
            component: () => import('@/views/QuizIntroPage.vue'),
            meta: { requiresAuth: true },
        },
        {
            path: '/quiz',
            name: 'quiz',
            component: () => import('@/views/QuizPage.vue'),
            meta: { requiresAuth: true },
        },
        {
            path: '/collections/:collectionId/practice',
            name: 'collection-practice',
            component: () => import('@/views/QuizPage.vue'),
            meta: { requiresAuth: true },
        },
        {
            path: '/',
            component: () => import('@/layouts/MainLayout.vue'),
            meta: { requiresAuth: true },
            children: [
                {
                    path: 'translation',
                    name: 'translation',
                    component: () => import('@/views/TranslationPage.vue'),
                },
                {
                    path: 'vocabulary',
                    name: 'vocabulary',
                    component: () => import('@/views/VocabularyPage.vue'),
                },
                {
                    path: 'collections',
                    name: 'collections',
                    component: () => import('@/views/CollectionsPage.vue'),
                },
                {
                    path: 'exercises',
                    name: 'exercises',
                    component: () => import('@/views/ExercisesPage.vue'),
                },
                {
                    path: 'statistics',
                    name: 'statistics',
                    component: () => import('@/views/StatisticsPage.vue'),
                },
                {
                    path: 'settings',
                    name: 'settings',
                    component: () => import('@/views/SettingsPage.vue'),
                },
                { path: 'users', redirect: '/admin/users' },
                { path: 'word-audios', redirect: '/admin/word-audios' },
                {
                    path: 'admin',
                    component: () => import('@/views/AdminPage.vue'),
                    meta: { requiresAdmin: true },
                    children: [
                        { path: '', redirect: '/admin/users' },
                        {
                            path: 'ai',
                            name: 'admin-ai',
                            component: () => import('@/views/AIModelsPage.vue'),
                        },
                        {
                            path: 'categorization',
                            name: 'categorization',
                            component: () => import('@/views/CategorizationPage.vue'),
                        },
                        {
                            path: 'dictionaries',
                            name: 'dictionaries',
                            component: () => import('@/views/DictionariesPage.vue'),
                        },
                        { path: 'users', name: 'users', component: () => import('@/views/UsersPage.vue') },
                        {
                            path: 'word-audios',
                            name: 'word-audios',
                            component: () => import('@/views/WordAudiosPage.vue'),
                        },
                        {
                            path: 'descriptions',
                            name: 'descriptions',
                            component: () => import('@/views/DescriptionsPage.vue'),
                        },
                    ],
                },
            ],
        },
    ],
})

let lastVersionCheck = 0
const VERSION_CHECK_INTERVAL = 60_000

const hasNewAppVersion = async () => {
    if (!import.meta.env.PROD || Date.now() - lastVersionCheck < VERSION_CHECK_INTERVAL) {
        return false
    }

    lastVersionCheck = Date.now()

    try {
        const response = await fetch('/', {
            cache: 'no-store',
            headers: { Accept: 'text/html' },
        })

        if (!response.ok) {
            return false
        }

        const html = await response.text()
        const version = html.match(/<meta name="app-version" content="([^"]+)">/)?.[1]

        return Boolean(version && version !== __APP_VERSION__)
    } catch {
        // A version check must never prevent navigation while offline or during a deployment.
        return false
    }
}

router.beforeEach(async (to) => {
    if (await hasNewAppVersion()) {
        window.location.assign(to.fullPath)
        return false
    }

    const authStore = useAuthStore()

    if (!authStore.hasCheckedAuth) {
        await authStore.getCurrentUser().catch(console.error)

        // Framed Mini Apps lose their in-memory session on a full reload.
        if ((to.meta.requiresAuth || to.meta.restoreTelegramSession) && !authStore.isAuthenticated) {
            const initData = getTelegramWebAppInitData()
            if (initData) await authStore.completeTelegramLogin({ init_data: initData }).catch(() => null)
        }
    }

    if (to.meta.requiresAuth && !authStore.isAuthenticated) {
        return '/'
    } else if (to.meta.requiresAdmin && (inAppWindow.value || !authStore.user?.is_admin)) {
        return { name: 'translation' }
    } else if (to.meta.guest && authStore.isAuthenticated) {
        return { name: 'translation' }
    }
})

export default router
