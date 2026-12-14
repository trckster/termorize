import type { ExerciseType } from '@/lib/exerciseTypes'
import apiCall, { hasApiAccessToken, setApiAccessToken, unwrapBody } from '@/api/index.ts'

export interface TelegramLoginStartResponse {
    auth_url: string
}

export interface TelegramLoginCallbackPayload {
    code?: string
    state?: string
    init_data?: string
}

export interface User {
    id: number
    username: string
    name: string
    settings: UserSettings
    is_admin: boolean
    guest_expires_at: string | null
    created_at: string
}

export interface UserSettings {
    quiz_exercise_types?: ExerciseType[]
    telegram_exercise_types?: ExerciseType[]
    system_language: string
    main_learning_language: string
    translation_source_language: string
    translation_target_language: string
    ignored_audio_languages: string[]
    ignored_description_languages: string[]
    time_zone: string
    telegram: UserTelegramSettings
}

export interface UserTelegramSettings {
    bot_enabled: boolean
    daily_idiom_enabled: boolean
    daily_questions_enabled: boolean
    daily_questions_count: number
    daily_questions_schedule: UserTelegramScheduleItem[]
}

export interface UserTelegramScheduleItem {
    from: string
    to: string
}

export const authApi = {
    async startTelegramLogin(): Promise<string> {
        return apiCall<TelegramLoginStartResponse>('/telegram/login/start', 'POST').then(
            (response) => response.body.auth_url
        )
    },

    async completeTelegramLogin(payload: TelegramLoginCallbackPayload): Promise<User | null> {
        const bearerSession = Boolean(payload.init_data) && window.parent !== window
        const { body } = await apiCall<(User & { access_token?: string }) | null>(
            '/telegram/login/callback',
            'POST',
            { ...payload, bearer_session: bearerSession || undefined },
            { 'X-Timezone': Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' }
        )
        if (!body) return null

        const { access_token, ...user } = body
        setApiAccessToken(bearerSession ? access_token : undefined)
        return user
    },

    async continueAsGuest(): Promise<User> {
        const { body } = await apiCall<User>(
            '/guest/login',
            'POST',
            {},
            {
                'X-Timezone': Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
            }
        )
        setApiAccessToken()
        return body
    },

    async getCurrentUser(): Promise<User | null> {
        return apiCall<User>('/me').then(unwrapBody)
    },

    async logout(expectedUserId?: number, pushEndpoint?: string): Promise<void> {
        if (!hasApiAccessToken())
            await apiCall<void>('/logout', 'POST', { expected_user_id: expectedUserId, push_endpoint: pushEndpoint })
        setApiAccessToken()
    },
}
