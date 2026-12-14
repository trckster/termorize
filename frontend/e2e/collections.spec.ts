import { expect, test } from '@playwright/test'

for (const isAdmin of [true, false]) {
    test(`New Collection creates ${isAdmin ? 'an admin draft' : 'a published personal collection'}`, async ({
        page,
    }) => {
        const writes: string[] = []
        let published = !isAdmin
        const detail = () => ({
            id: 'one',
            title: 'Animals',
            is_admin: isAdmin,
            is_owner: true,
            is_published: published,
            share_path: published ? '/collections/join/animals-token' : undefined,
            languages: [],
            translations: [],
            translation_count: 0,
            vocabulary_count: 0,
            user_add_count: 0,
            created_at: '2026-10-27T12:00:00Z',
        })
        await page.route('http://127.0.0.1:4173/api/**', async (route) => {
            const request = route.request()
            const path = new URL(request.url()).pathname
            if (request.method() === 'POST' && path.startsWith('/api/collections')) writes.push(path)
            if (path === '/api/me')
                return route.fulfill({
                    json: {
                        id: 1,
                        username: 'owner',
                        is_admin: isAdmin,
                        guest_expires_at: null,
                        settings: {
                            system_language: 'en',
                            translation_source_language: 'en',
                            translation_target_language: 'it',
                            ignored_audio_languages: [],
                            ignored_description_languages: [],
                            telegram: { daily_questions_schedule: [] },
                        },
                    },
                })
            if (path === '/api/settings') return route.fulfill({ json: { languages: ['en', 'it'] } })
            if (path === '/api/collections') {
                if (request.method() === 'POST') return route.fulfill({ status: 201, json: detail() })
                return route.fulfill({
                    json: { data: [], pagination: { page: 1, page_size: 50, total: 0, total_pages: 0 } },
                })
            }
            if (path === '/api/collections/one/publish') {
                published = request.postDataJSON().is_published
                return route.fulfill({ json: detail() })
            }
            if (path === '/api/collections/one') return route.fulfill({ json: detail() })
            return route.fulfill({ json: {} })
        })

        await page.goto('/collections')
        const create = page.waitForRequest(
            (req) => req.method() === 'POST' && new URL(req.url()).pathname === '/api/collections'
        )
        await page.getByRole('button', { name: 'New Collection' }).first().click()
        expect((await create).postDataJSON()).toEqual({ title: expect.any(String) })
        await expect(page).toHaveURL(/\/collections\/one$/)
        const button = (name: string) => page.getByRole('button', { name, exact: true })
        await expect(button('Add Translation').first()).toBeVisible()
        expect(writes).toEqual(['/api/collections'])
        if (!isAdmin) {
            await expect(button('Share')).toBeEnabled()
            await expect(button('Unpublish')).toHaveCount(0)
            return
        }
        await expect(button('Share')).toBeDisabled()
        await button('Publish').click()
        await expect(button('Share')).toBeEnabled()
        await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
        await button('Share').click()
        await expect
            .poll(() => page.evaluate(() => navigator.clipboard.readText()))
            .toBe('http://127.0.0.1:4173/collections/join/animals-token')
        await button('Unpublish').click()
        await expect(button('Share')).toBeDisabled()
    })
}

for (const isOwner of [true, false]) {
    test(`Select all translations as ${isOwner ? 'owner' : 'reader'}`, async ({ page }) => {
        const translations = Array.from({ length: 100 }, (_, i) => ({
            id: String(i),
            original: { id: 'en' + i, language: 'en', word: ['cat', 'dog', 'fox', 'owl', 'bear'][i] ?? 'animal ' + i },
            translation: {
                id: 'ru' + i,
                language: 'ru',
                word: ['кошка', 'собака', 'лиса', 'сова', 'медведь'][i] ?? 'животное ' + i,
            },
        }))
        await page.route('http://127.0.0.1:4173/api/**', async (route) => {
            const path = new URL(route.request().url()).pathname
            if (path === '/api/me')
                return route.fulfill({ json: { id: 1, username: 'reader', settings: { system_language: 'ru' } } })
            if (path === '/api/settings') return route.fulfill({ json: { languages: ['en', 'ru'] } })
            if (path === '/api/collections/animals')
                return route.fulfill({
                    json: {
                        id: 'animals',
                        title: 'Животные',
                        is_owner: isOwner,
                        is_published: true,
                        languages: ['en', 'ru'],
                        translations,
                        translation_count: translations.length,
                        vocabulary_count: 0,
                        user_add_count: 0,
                        created_at: '2026-10-27T12:00:00Z',
                    },
                })
            return route.fulfill({ json: { added: 2, skipped: 0, user_add_count: 1 } })
        })
        await page.goto('/collections/animals')
        const all = page.getByRole('checkbox', { name: 'Выбрать все переводы' })
        const rows = page.getByRole('checkbox', { name: 'Выбрать перевод', exact: true })
        await page.getByRole('button', { name: 'Добавить часть' }).click()
        await expect(all).toBeChecked()
        for (const width of [1200, 390]) {
            await page.setViewportSize({ width, height: 900 })
            const header = await all.boundingBox()
            const row = await rows.first().boundingBox()
            expect(header!.x).toBe(row!.x)
            expect(header!.y).toBeLessThan(row!.y)
        }
        await all.click()
        await expect(page.locator('input:checked')).toHaveCount(0)
        await expect(page.getByRole('button', { name: 'Добавить 0' })).toBeDisabled()
        await rows.first().click()
        await expect(all).toHaveJSProperty('indeterminate', true)
        await all.click()
        await expect(page.locator('input:checked')).toHaveCount(0)
        await expect(all).toHaveJSProperty('indeterminate', false)
        await all.click()
        await expect(page.locator('input:checked')).toHaveCount(101)
        await all.click()
        await rows.first().click()
        await rows.nth(2).click()
        const add = page.waitForRequest('**/add-to-vocabulary')
        await page.getByRole('button', { name: 'Добавить 2' }).click()
        expect((await add).postDataJSON()).toEqual({ translation_ids: ['0', '2'] })
        await expect(all).toHaveCount(0)
    })
}
