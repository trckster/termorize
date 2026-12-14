import { defineStore } from 'pinia'
import { setPushAccount, preparePushLogout } from '@/lib/push'
import { ref, computed, watch } from 'vue'
import { authApi, type TelegramLoginCallbackPayload, type User } from '@/api/auth.ts'

export const useAuthStore = defineStore('auth', () => {
    const user = ref<User | null>(null)
    watch(() => user.value?.id, setPushAccount, { flush: 'sync' })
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
        const signingOut = user.value?.id
        const push = await preparePushLogout().catch(() => undefined)
        try {
            await authApi.logout(signingOut, push?.endpoint)
            void push?.finish().catch(() => {})
            user.value = null
            return true
        } catch (error) {
            if ((error as { status?: number }).status === 412) {
                window.location.reload()
                return false
            }
            setPushAccount(user.value?.id)
            throw error
        }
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
