import type { RouteRecordRaw } from 'vue-router'

export const adminRoutes: RouteRecordRaw[] = [
    { path: 'users', redirect: '/admin/users' },
    { path: 'word-audios', redirect: '/admin/word-audios' },
    {
        path: 'admin',
        component: () => import('@/views/AdminPage.vue'),
        meta: { requiresAdmin: true },
        children: [
            { path: '', redirect: '/admin/users' },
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
]
