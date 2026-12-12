import { expect, test } from '@playwright/test'

test('exercise preferences start enabled and persist independently', async ({ page }, testInfo) => {
    const user = {
        id: 1,
        username: 'learner',
        name: 'Анна',
        guest_expires_at: null,
        settings: {
            system_language: 'ru',
            main_learning_language: 'en',
            time_zone: 'Europe/Rome',
            translation_source_language: 'en',
            translation_target_language: 'ru',
            ignored_audio_languages: [],
            ignored_description_languages: [],
            telegram: {
                bot_enabled: true,
                daily_questions_enabled: true,
                daily_questions_count: 5,
                daily_questions_schedule: [{ from: '09:00', to: '18:00' }],
            },
        },
    }
    await page.route('https://telegram.org/js/telegram-web-app.js', (route) => route.fulfill({ body: '' }))
    await page.route('/api/**', (route) => {
        const path = new URL(route.request().url()).pathname
        if (path === '/api/me') return route.fulfill({ json: user })
        if (path === '/api/settings') {
            if (route.request().method() === 'PUT') {
                user.settings = route.request().postDataJSON()
                return route.fulfill({ json: user })
            }
            return route.fulfill({ json: { languages: ['ru', 'en'] } })
        }
        return route.fulfill({ json: {} })
    })
    await page.goto('/settings')
    const card = page.locator('#exercise-preferences')
    const bot = card.getByRole('group', { name: /Telegram-бот/ })
    const quiz = card.getByRole('group', { name: /Онлайн-квиз/ })
    await expect(card.locator('input:checked')).toHaveCount(26)
    await bot.getByLabel('Аудио', { exact: true }).uncheck()
    await bot.getByLabel('Обратное аудио').uncheck()
    await quiz.getByLabel('Найти пары').uncheck()
    await page.getByRole('button', { name: 'Сохранить', exact: true }).click()
    await expect(page.getByRole('button', { name: 'Сохранить', exact: true })).toHaveCount(0)
    await page.reload()
    await expect(bot.getByLabel('Аудио', { exact: true })).not.toBeChecked()
    await expect(quiz.getByLabel('Аудио', { exact: true })).toBeChecked()
    await expect(quiz.getByLabel('Найти пары')).not.toBeChecked()
    await expect(bot.getByLabel('Найти пары')).toBeChecked()
    await page.mouse.move(0, 0)
    await card.screenshot({ path: testInfo.outputPath('desktop.png') })
    await page.setViewportSize({ width: 390, height: 1700 })
    await card.evaluate((element) => element.scrollIntoView({ block: 'center', behavior: 'instant' }))
    await card.screenshot({ path: testInfo.outputPath('mobile.png') })
    await page.setViewportSize({ width: 390, height: 844 })
    for (const input of (await bot.getByRole('checkbox').all()).slice(0, -1)) {
        await input.uncheck()
    }
    await expect(bot.getByLabel('Найти пары')).toBeDisabled()
})
