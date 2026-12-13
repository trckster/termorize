import { defineStore } from 'pinia'
import { checkPush, disconnectPushOnLogout } from '@/lib/push'
import { ref, computed, watch } from 'vue'
import { authApi, type TelegramLoginCallbackPayload, type User } from '@/api/auth.ts'

export const useAuthStore = defineStore('auth', () => {
    const user = ref<User | null>(null)
    watch(
        () => user.value?.id,
        (id) => {
            if (id) void checkPush().catch(() => {})
        }
    )
    const isAuthenticated = computed(() => !!user.value)
    const hasCheckedAuth = ref(false)

    const startTelegramLogin = async () => {
        return authApi.startTelegramLogin()
    }

    const completeTelegramLogin = async (payload: TelegramLoginCallbackPayload) => {
        user.value = await authApi.completeTelegramLogin(payload)
        hasCheckedAuth.value = true
    }

    const continueAsGuest = async () => {
        user.value = await authApi.continueAsGuest()
        hasCheckedAuth.value = true
    }

    const logout = async () => {
        const signingOut = user.value
        await disconnectPushOnLogout(() => !user.value || user.value === signingOut).catch(() => {})
        await authApi.logout()
        user.value = null
    }

    const getCurrentUser = async () => {
        if (isAuthenticated.value) {
            hasCheckedAuth.value = true
            return user.value
        }

        user.value = await authApi.getCurrentUser().catch(() => null)
        hasCheckedAuth.value = true
        return user.value
    }

    return {
        user,
        isAuthenticated,
        hasCheckedAuth,
        startTelegramLogin,
        completeTelegramLogin,
        continueAsGuest,
        logout,
        getCurrentUser,
    }
})
