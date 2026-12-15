import { expect, test, type Page } from '@playwright/test'

test.use({
    viewport: { width: 390, height: 844 },
    userAgent: 'Mozilla/5.0 (Linux; Android 15) AppleWebKit/537.36 Chrome/133.0.0.0 Mobile Safari/537.36',
})

async function setup(page: Page, signedIn = false, telegram = false, userId = 42) {
    await page.route('https://telegram.org/**', (route) =>
        route.fulfill({
            contentType: 'application/javascript',
            body: telegram ? 'window.Telegram = { WebApp: { initData: "telegram-test" } }' : '',
        })
    )
    await page.route('https://fonts.googleapis.com/**', (route) => route.abort())
    await page.route('http://127.0.0.1:4173/api/**', (route) => {
        const path = new URL(route.request().url()).pathname
        if (path === '/api/admin/users') return route.fulfill({ json: { data: [], total: 0 } })
        if (path !== '/api/me') return route.fulfill({ json: { languages: ['en', 'it'] } })
        if (!signedIn) return route.fulfill({ status: 401, json: {} })
        return route.fulfill({
            json: {
                id: userId,
                name: 'Alex',
                is_admin: true,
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
    })
}

const install = (page: Page) => page.getByRole('button', { name: 'Install Termorize' })

async function offerInstall(page: Page, outcome: 'accepted' | 'dismissed' | 'failed') {
    return page.evaluate((outcome) => {
        const event = Object.assign(new Event('beforeinstallprompt', { cancelable: true }), {
            prompt: async () => {
                if (outcome === 'failed') throw new Error('Install prompt unavailable')
                document.body.dataset.prompts = String(Number(document.body.dataset.prompts || 0) + 1)
            },
            userChoice: Promise.resolve({ outcome }),
        })
        window.dispatchEvent(event)
        return event.defaultPrevented
    }, outcome)
}

test('landing waits for a tap, consumes each prompt once and hides the action on acceptance', async ({ page }) => {
    await setup(page)
    await page.goto('/')
    await expect(install(page)).toBeVisible()
    expect(await offerInstall(page, 'dismissed')).toBe(true)
    await expect(page.locator('body')).not.toHaveAttribute('data-prompts')
    await install(page).click()
    await expect(page.locator('body')).toHaveAttribute('data-prompts', '1')
    await install(page).click()
    await expect(page.getByText(/Install and create shortcut/)).toBeVisible()
    expect(await offerInstall(page, 'accepted')).toBe(true)
    await install(page).click()
    await expect(page.locator('body')).toHaveAttribute('data-prompts', '2')
    await expect(install(page)).toHaveCount(0)
})

test('a failed install prompt opens Android instructions that can be collapsed', async ({ page }) => {
    await setup(page, true)
    await page.goto('/settings')
    await expect(install(page)).toBeVisible()
    await offerInstall(page, 'failed')
    await install(page).click()
    const instructions = page.getByText(/Install and create shortcut/)
    await expect(instructions).toBeVisible()
    await expect(install(page)).toHaveAttribute('aria-expanded', 'true')
    await install(page).click()
    await expect(instructions).toBeHidden()
    await expect(install(page)).toHaveAttribute('aria-expanded', 'false')
})

const iphone = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15'
for (const browser of ['Version/18.0', 'CriOS/133.0', 'FxiOS/135.0']) {
    test.describe(`iPhone ${browser}`, () => {
        test.use({ userAgent: `${iphone} ${browser} Mobile/15E148 Safari/604.1` })

        test('shows Share first and keeps troubleshooting optional', async ({ page }) => {
            await setup(page)
            await page.goto('/')
            await install(page).click()
            const steps = page.locator('.install-steps')
            await expect(steps.getByRole('listitem')).toHaveText([/Share/, /Add to Home Screen/, /Open as Web App/])
            await expect(steps).not.toContainText(/Safari|Chrome/)
            const fallback = page.getByText(/try Safari/)
            await expect(fallback).toBeHidden()
            await page.getByText('Can’t find the option?').click()
            await expect(fallback).toBeVisible()
            await install(page).click()
            await expect(steps).toBeHidden()
        })
    })
}

test.describe('Russian device with an English account', () => {
    test.use({ userAgent: iphone, locale: 'ru-RU', viewport: { width: 320, height: 700 } })

    test('uses the phone language before sign-in and the account language in Settings', async ({ page }) => {
        await setup(page)
        await page.goto('/')
        await page.getByRole('button', { name: 'Установить Termorize' }).click()
        await expect(page.getByText(/Нажмите «Поделиться»/)).toBeVisible()
        await page.getByText('Нет такого пункта?').click()
        await expect(page.getByText(/Редактировать действия/)).toBeVisible()
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
        await setup(page, true)
        await page.goto('/settings')
        await install(page).click()
        await expect(page.getByText(/Add to Home Screen/)).toBeVisible()
    })
})

for (const [browser, token, instruction] of [
    ['Firefox', 'Gecko/133.0 Firefox/133.0', 'Add automatically'],
    ['Samsung Internet', 'SamsungBrowser/27.0 Chrome/133.0.0.0 Mobile Safari/537.36', 'Add page to'],
    ['Edge', 'Chrome/133.0.0.0 Mobile Safari/537.36 EdgA/133.0', 'Open the browser menu'],
]) {
    test.describe(`Android ${browser}`, () => {
        test.use({ userAgent: `Mozilla/5.0 (Linux; Android 15) ${token}` })

        test('offers the local menu and prefers a browser prompt when available', async ({ page }) => {
            await setup(page, true)
            await page.goto('/settings')
            await install(page).click()
            await expect(page.locator('.install-steps')).toContainText(instruction)
            await expect(page.locator('.install-steps')).not.toContainText(/Chrome|Safari/)
            await offerInstall(page, 'accepted')
            await install(page).click()
            await expect(page.locator('body')).toHaveAttribute('data-prompts', '1')
            await expect(install(page)).toHaveCount(0)
        })
    })
}

test.describe('desktop', () => {
    test.use({ userAgent: 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/133.0.0.0 Safari/537.36' })

    test('a failed install prompt leaves a dismissible message', async ({ page }) => {
        await setup(page, true)
        await page.goto('/settings')
        await expect(page.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible()
        await offerInstall(page, 'failed')
        await install(page).click()
        const message = page.getByText(/Try installing from your browser menu/)
        await expect(message).toBeVisible()
        await expect(install(page)).toHaveCount(0)
        await page.getByRole('button', { name: 'Close', exact: true }).click()
        await expect(message).toBeHidden()
    })
})

test('Settings offers browser instructions and responds to installation outside the app', async ({ page }) => {
    await setup(page, true)
    await page.goto('/settings')
    await install(page).click()
    await expect(page.getByText(/Add to Home screen/)).toBeVisible()
    await page.evaluate(() => window.dispatchEvent(new Event('appinstalled')))
    await expect(install(page)).toHaveCount(0)
})

function launchStandalone(page: Page) {
    return page.addInitScript(() => {
        const matchMedia = window.matchMedia.bind(window)
        window.matchMedia = (query) => matchMedia(query === '(display-mode: standalone)' ? 'all' : query)
    })
}

test('moving an open Admin tab into the installed app returns to Translation', async ({ page }) => {
    await setup(page, true)
    await page.addInitScript(() => {
        const matchMedia = window.matchMedia.bind(window)
        const standalone = matchMedia('(display-mode: standalone)')
        window.matchMedia = (query) => (query === standalone.media ? standalone : matchMedia(query))
    })
    await page.goto('/admin/users')
    const admin = page.getByRole('heading', { name: 'Admin', exact: true })
    await expect(admin).toBeVisible()
    await page.evaluate(() => {
        const standalone = window.matchMedia('(display-mode: standalone)')
        standalone.dispatchEvent(new MediaQueryListEvent('change', { matches: true }))
    })
    await expect(page).toHaveURL(/\/translation$/)
    await expect(admin).toBeHidden()
})

test('standalone opens at sign-in or translation based on the existing session', async ({ page }) => {
    await launchStandalone(page)
    await setup(page)
    await page.goto('/')
    await expect(page.getByRole('button', { name: 'Continue via Telegram' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Try without registration' })).toBeVisible()
    await expect(install(page)).toHaveCount(0)
    await setup(page, true)
    await page.goto('/')
    await expect(page).toHaveURL(/\/translation$/)
    await expect(page.getByRole('dialog', { name: 'Install app on Android' })).toHaveCount(0)
    expect(await page.evaluate(() => localStorage.getItem('termorize:install-hint-shown'))).toBeNull()
})

test('Android browser suppresses installation when the app is already installed', async ({ page }) => {
    await setup(page)
    await page.addInitScript(() => {
        Object.defineProperty(navigator, 'getInstalledRelatedApps', { value: async () => [{ platform: 'webapp' }] })
    })
    await page.goto('/')
    await expect(page.getByRole('heading', { name: /Remember more/ })).toBeVisible()
    await expect(install(page)).toHaveCount(0)
})

for (const mode of ['standalone', 'Telegram']) {
    test(`${mode} hides the install action`, async ({ page }) => {
        await setup(page, true, mode === 'Telegram')
        if (mode === 'standalone') await launchStandalone(page)
        await page.goto('/settings')
        await expect(page.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible()
        await offerInstall(page, 'accepted')
        await expect(install(page)).toHaveCount(0)
        if (mode === 'standalone') {
            await page.getByRole('button', { name: 'Open profile menu' }).click()
            await expect(page.getByRole('menuitem', { name: 'Admin' })).toHaveCount(0)
            await page.goto('/admin/users')
            await expect(page).toHaveURL(/\/translation$/)
        }
    })
}

test('manifest loads launcher icons and offline navigation can be retried', async ({ page, context }) => {
    await setup(page)
    await page.goto('/')
    const manifest = await page.evaluate(async () => {
        const url = document.querySelector<HTMLLinkElement>('link[rel=manifest]')!.href
        const manifest = await (await fetch(url)).json()
        for (const icon of manifest.icons) {
            const image = new Image()
            image.src = icon.src
            await image.decode()
            if (icon.sizes !== `${image.naturalWidth}x${image.naturalHeight}`) throw new Error(icon.src)
        }
        return manifest
    })
    expect(manifest.display).toBe('standalone')
    expect(manifest.icons).toEqual(
        expect.arrayContaining([
            expect.objectContaining({ sizes: '192x192' }),
            expect.objectContaining({ sizes: '512x512', purpose: 'maskable' }),
        ])
    )
    // The development server skips automatic registration.
    await page.evaluate(async () => {
        await navigator.serviceWorker.register('/sw.js')
        await navigator.serviceWorker.ready
    })
    await context.setOffline(true)
    await page.reload()
    await expect(page.getByRole('button', { name: 'Retry' })).toBeVisible()
    await context.setOffline(false)
    await page.getByRole('button', { name: 'Retry' }).click()
    await expect(install(page)).toBeVisible()
})

for (const platform of ['iphone', 'android']) {
    test(`first standalone launch on ${platform} retries with the same ID until acknowledged`, async ({ page }) => {
        await setup(page)
        if (platform === 'iphone') {
            await page.addInitScript(() => {
                Object.defineProperty(navigator, 'userAgent', { value: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0)' })
                Object.defineProperty(navigator, 'standalone', { value: true })
            })
        } else {
            await launchStandalone(page)
        }
        const reports: { id: string; platform: string }[] = []
        await page.route('**/api/pwa-installs', (route) => {
            reports.push(route.request().postDataJSON())
            return route.fulfill({ status: reports.length === 1 ? 503 : 204 })
        })
        await page.goto('/')
        await expect.poll(() => reports.length).toBe(1)
        expect(reports[0].platform).toBe(platform)
        expect(reports[0].id).toMatch(/^[a-f0-9-]{36}$/)
        await page.reload()
        await expect.poll(() => page.evaluate(() => localStorage.getItem('termorize.pwa-install'))).toBe('reported')
        await page.reload()
        await expect(page.getByRole('button', { name: 'Continue via Telegram' })).toBeVisible()
        expect(reports).toEqual([reports[0], reports[0]])
    })
}

test('admin shows mobile installs even without recent users and browser visits do not count', async ({ page }) => {
    await setup(page, true)
    const reports: string[] = []
    page.on('request', (request) => {
        if (request.url().endsWith('/pwa-installs')) reports.push(request.url())
    })
    await page.route('**/api/admin/users', (route) =>
        route.fulfill({
            json: {
                data: [],
                total: 0,
                pwa_installs: {
                    iphone: { last_7_days: 1, last_30_days: 3, total: 8 },
                    android: { last_7_days: 0, last_30_days: 0, total: 0 },
                },
            },
        })
    )
    await page.goto('/admin/users')
    await expect(page.getByRole('row', { name: 'iPhone 1 3 8' })).toBeVisible()
    await expect(page.getByRole('row', { name: 'Android 0 0 0' })).toBeVisible()
    expect(reports).toEqual([])
})

test.describe('pull to refresh', () => {
    test.use({ hasTouch: true })

    test('a gradual pull over a text area refreshes only at its upper edge', async ({ page }) => {
        await setup(page, true)
        await launchStandalone(page)
        await page.goto('/translation')
        const field = page.locator('#source-text')
        await expect(field).toBeVisible()
        await field.evaluate((el: HTMLTextAreaElement) => {
            el.value = 'line\n'.repeat(100)
            el.style.overflowY = 'auto'
            el.scrollTop = 300
        })
        const session = await page.context().newCDPSession(page)
        const indicator = page.locator('.pull-refresh-active')
        const pull = async () => {
            const box = (await field.boundingBox())!
            for (const dy of [0, 12, 24, 42, 65]) {
                await session.send('Input.dispatchTouchEvent', {
                    type: dy ? 'touchMove' : 'touchStart',
                    touchPoints: [{ x: box.x + 30, y: box.y + 15 + dy }],
                })
            }
        }
        await pull()
        await expect(indicator).toHaveCSS('opacity', '0')
        await session.send('Input.dispatchTouchEvent', { type: 'touchCancel', touchPoints: [] })
        await field.evaluate((el) => (el.scrollTop = 0))
        await pull()
        await expect(indicator).toHaveCSS('opacity', '1')
        const navigation = page.waitForEvent('framenavigated', (frame) => frame === page.mainFrame())
        await session.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] })
        await navigation
        await expect(page).toHaveURL(/\/translation$/)
    })

    test('standalone reloads only on release after a 50px pull at the top', async ({ page }) => {
        await setup(page, true)
        await launchStandalone(page)
        await page.goto('/settings')
        const indicator = page.locator('.pull-refresh-active')
        await expect(page.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible()
        const session = await page.context().newCDPSession(page)
        const touch = (type: 'touchStart' | 'touchMove' | 'touchEnd' | 'touchCancel', y?: number) =>
            session.send('Input.dispatchTouchEvent', { type, touchPoints: y ? [{ x: 30, y }] : [] })
        const pull = async (distance: number) => {
            await touch('touchStart', 210)
            await touch('touchMove', 210 + distance)
        }

        const header = page.locator('header').first()
        const nav = page.getByRole('navigation', { name: 'Main navigation' })
        const top = (element: typeof nav) => element.evaluate((el) => el.getBoundingClientRect().top)
        const navTop = await top(nav)
        await pull(49)
        await expect(indicator).toHaveCSS('height', '49px')
        expect(await top(header)).toBe(49)
        expect(await top(nav)).toBe(navTop + 49)
        await expect(indicator).toHaveCSS('opacity', '0.98')
        await touch('touchEnd')
        await expect(indicator).toHaveCSS('opacity', '0')
        await expect.poll(() => top(header)).toBe(0)
        expect(await top(nav)).toBe(navTop)
        await pull(160)
        const offset = await top(header)
        expect(offset).toBeGreaterThan(50)
        expect(offset).toBeLessThan(90)
        expect((await indicator.boundingBox())!.height).toBe(offset)
        await touch('touchCancel')
        await expect(indicator).toHaveCSS('opacity', '0')
        await pull(50)
        await expect(indicator).toHaveCSS('opacity', '1')
        const navigation = page.waitForEvent('framenavigated', (frame) => frame === page.mainFrame())
        await touch('touchEnd')
        await navigation
        expect(
            await page.evaluate(
                () => (performance.getEntriesByType('navigation')[0] as PerformanceNavigationTiming).type
            )
        ).toBe('reload')

        await expect(page.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible()
        await page.evaluate(() => {
            document.body.style.minHeight = '200vh'
            window.scrollTo(0, 300)
        })
        await pull(70)
        await touch('touchEnd')
        await expect(indicator).toHaveCSS('opacity', '0')
    })
})

test('Mini App opens only the public install URL via Telegram', async ({ page }) => {
    await setup(page, true, true)
    await page.goto('/settings?from=private')
    const link = page.getByRole('link', { name: 'Open in browser to install' })
    await expect(link).toBeVisible()
    await page.evaluate(() => {
        window.Telegram!.WebApp!.openLink = (url) => {
            document.body.dataset.external = url
        }
    })
    await link.click()
    await expect(page.locator('body')).toHaveAttribute('data-external', 'http://127.0.0.1:4173/install')
})

test('public install page shows instructions and handles a late prompt', async ({ page }) => {
    await setup(page)
    await page.goto('/install')
    await expect(page.getByText(/Install and create shortcut/)).toBeVisible()
    await offerInstall(page, 'accepted')
    await install(page).click()
    await expect(page.getByRole('status').filter({ hasText: 'Termorize is installed.' })).toBeVisible()
})

test('install hint shows browser steps once even if reloaded before dismissal', async ({ page }) => {
    await setup(page, true)
    await page.goto('/translation')
    const hint = page.getByRole('dialog', { name: 'Install app on Android' })
    await expect(hint).not.toContainText('Open the three-dot menu')
    await hint.getByRole('button', { name: 'Install app on Android' }).click()
    await expect(hint).toContainText('Open the three-dot menu')
    await page.reload()
    await expect(page.locator('nav').first()).toBeVisible()
    await expect(hint).toHaveCount(0)
})

test('install hint responds to a native offer and closes after installation', async ({ page }) => {
    await setup(page, true)
    await page.goto('/translation')
    const hint = page.getByRole('dialog', { name: 'Install app on Android' })
    await expect(hint).toBeVisible()
    await offerInstall(page, 'accepted')
    await hint.getByRole('button', { name: 'Install app on Android' }).click()
    await expect(page.locator('body')).toHaveAttribute('data-prompts', '1')
    await expect(hint).toHaveCount(0)
})

test('Telegram offers the public install link and remembers dismissal', async ({ page }) => {
    await setup(page, true, true)
    await page.goto('/translation')
    const hint = page.getByRole('dialog', { name: 'Install app on Android' })
    await expect(hint.getByRole('link')).toHaveAttribute('href', /\/install$/)
    await hint.getByRole('button', { name: 'Close' }).click()
    await expect(hint).toHaveCount(0)
    await page.reload()
    await expect(page.getByRole('navigation').first()).toBeVisible()
    await expect(hint).toHaveCount(0)
})

test.describe('desktop install hint', () => {
    test.use({
        userAgent: 'Mozilla/5.0 (X11; Linux x86_64) Chrome/133.0.0.0 Safari/537.36',
        viewport: { width: 1440, height: 900 },
    })

    test('waits for a native offer and closes after cancellation', async ({ page }) => {
        await setup(page, true)
        await page.goto('/translation')
        await expect(page.getByRole('navigation').first()).toBeVisible()
        const hint = page.getByRole('dialog', { name: 'Install app on Linux' })
        await expect(hint).toHaveCount(0)
        await offerInstall(page, 'dismissed')
        await expect(hint).toBeVisible()
        await hint.getByRole('button', { name: 'Install app on Linux' }).click()
        await expect(hint).toHaveCount(0)
    })
})

test.describe('iPhone install hint', () => {
    test.use({ userAgent: iphone })
    test('shows Share instructions and closes on Escape', async ({ page }) => {
        await setup(page, true)
        await page.goto('/translation')
        const hint = page.getByRole('dialog', { name: 'Install app on iOS' })
        await expect(hint).toBeVisible()
        await expect(hint).not.toContainText('Add to Home Screen')
        await hint.getByRole('button', { name: 'Install app on iOS' }).click()
        await expect(hint).toContainText('Add to Home Screen')
        await page.keyboard.press('Escape')
        await expect(hint).toHaveCount(0)
    })
})

test('push is opt-in per browser, can be tested, and disconnects on sign out', async ({ page }) => {
    await setup(page, true)
    const endpoint = 'https://web.push.apple.com/device'
    const requests: string[] = []
    await page.route('**/api/settings', (route) =>
        route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
    )
    await page.route('**/api/push-subscriptions**', (route) => {
        const request = route.request()
        expect(request.postDataJSON().endpoint).toBe(endpoint)
        requests.push(request.method() + ' ' + new URL(request.url()).pathname)
        return route.fulfill({ status: 204 })
    })
    await page.addInitScript((endpoint) => {
        Object.defineProperty(Notification, 'permission', { value: 'default' })
        let subscribed = false
        const subscription = {
            endpoint,
            options: {},
            toJSON: () => ({ endpoint, keys: { auth: 'auth', p256dh: 'key' } }),
            unsubscribe: async () => {
                subscribed = false
                document.body.dataset.revoked = 'yes'
            },
        }
        const registration = {
            pushManager: {
                getSubscription: async () => (subscribed ? subscription : null),
                subscribe: async () => {
                    if (!navigator.userActivation.isActive) throw new Error('Missing user gesture')
                    subscribed = true
                    delete document.body.dataset.revoked
                    return subscription
                },
            },
        }
        Object.defineProperty(navigator, 'serviceWorker', {
            value: {
                getRegistration: async () => registration,
                register: async () => registration,
                ready: Promise.resolve(registration),
            },
        })
    }, endpoint)
    await page.goto('/settings')
    const enable = page.getByRole('button', { name: 'Enable notifications' })
    await expect(enable).toBeEnabled()
    expect(requests).toEqual([])
    await enable.click()
    await page.getByRole('button', { name: 'Send test notification' }).click()
    await expect(page.getByText('Test notification sent.')).toBeVisible()
    await page.getByRole('button', { name: 'Turn off', exact: true }).click()
    await enable.click()
    await expect(page.getByRole('button', { name: 'Send test notification' })).toBeVisible()
    await page.evaluate(() => {
        navigator.serviceWorker.getRegistration = () => new Promise(() => {})
    })
    const signedOut = page.waitForRequest('**/api/logout', { timeout: 5000 })
    await page.locator('header [aria-haspopup="menu"]').click()
    await page.getByRole('menuitem', { name: 'Logout' }).click()
    await expect(page.locator('body')).toHaveAttribute('data-revoked', 'yes')
    expect((await signedOut).postDataJSON().push_endpoint).toBe(endpoint)
    await expect
        .poll(() => requests)
        .toEqual([
            'PUT /api/push-subscriptions',
            'POST /api/push-subscriptions/test',
            'DELETE /api/push-subscriptions',
            'PUT /api/push-subscriptions',
        ])
})

test('a subscription belonging to another account is revoked without subscribing again', async ({ page }) => {
    await setup(page, true)
    await page.route('**/api/settings', (route) =>
        route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
    )
    await page.route('**/api/push-subscriptions/status', (route) =>
        route.fulfill({ json: { enabled: false, revoke: true } })
    )
    await page.addInitScript(() => {
        Object.defineProperty(Notification, 'permission', { value: 'granted' })
        const registration = {
            pushManager: {
                getSubscription: async () => ({
                    endpoint: 'https://web.push.apple.com/previous',
                    toJSON: () => ({ endpoint: 'https://web.push.apple.com/previous' }),
                    unsubscribe: async () => {
                        document.body.dataset.revoked = 'yes'
                    },
                }),
            },
        }
        Object.defineProperty(navigator, 'serviceWorker', {
            value: {
                getRegistration: async () => registration,
                register: async () => registration,
                ready: Promise.resolve(registration),
            },
        })
    })
    await page.goto('/settings')
    await expect(page.locator('body')).toHaveAttribute('data-revoked', 'yes')
    await expect(page.getByRole('button', { name: 'Enable notifications' })).toBeEnabled()
})

for (const switched of [false, true]) {
    test(`late sign-out lookup ${switched ? 'preserves a new account' : 'revokes the signed-out subscription'}`, async ({
        page,
        context,
    }) => {
        await setup(page, true)
        await mockSharedPush(page)
        await page.addInitScript(() => {
            const getRegistration = navigator.serviceWorker.getRegistration.bind(navigator.serviceWorker)
            navigator.serviceWorker.getRegistration = async () => {
                await new Promise((resolve) => window.addEventListener('finish-lookup', resolve, { once: true }))
                return getRegistration()
            }
        })
        await page.route('**/api/push-subscriptions', (route) => {
            expect(route.request().postDataJSON().expected_user_id).toBe(42)
            return route.fulfill({ status: switched ? 412 : 401 })
        })
        await page.goto('/settings')
        const signedOut = page.waitForResponse('**/api/logout', { timeout: 5000 })
        await page.locator('header [aria-haspopup="menu"]').click()
        await page.getByRole('menuitem', { name: 'Logout' }).click()
        await signedOut
        if (switched) {
            const nextTab = await context.newPage()
            await setup(nextTab, true, false, 43)
            await mockSharedPush(nextTab)
            await nextTab.route('**/api/settings', (route) =>
                route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
            )
            await nextTab.goto('/settings')
            await nextTab.getByRole('button', { name: 'Enable notifications' }).click()
            await expect(nextTab.getByRole('button', { name: 'Send test notification' })).toBeVisible()
        } else {
            await page.evaluate(() => localStorage.setItem('test-subscription', 'active'))
        }
        const checked = page.waitForResponse('**/api/push-subscriptions', { timeout: 5000 })
        await page.evaluate(() => window.dispatchEvent(new Event('finish-lookup')))
        await (await checked).finished()
        await expect
            .poll(() => page.evaluate(() => localStorage.getItem('test-subscription')))
            .toBe(switched ? 'active' : null)
    })
}

test('sign-out cancels an opt-in while the browser is still asking for permission', async ({ page }) => {
    await setup(page, true)
    await page.route('**/api/settings', (route) =>
        route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
    )
    const registrations: string[] = []
    await page.route('**/api/push-subscriptions', (route) => {
        if (route.request().method() === 'PUT') registrations.push(route.request().url())
        return route.fulfill({ status: 204 })
    })
    await page.route('**/api/logout', () => {})
    await page.addInitScript(() => {
        Object.defineProperty(Notification, 'permission', { value: 'default' })
        const registration = {
            pushManager: {
                getSubscription: async () => null,
                subscribe: async () => {
                    await new Promise((resolve) => window.addEventListener('grant-push', resolve, { once: true }))
                    return {
                        endpoint: 'https://web.push.apple.com/pending',
                        toJSON: () => ({ endpoint: 'https://web.push.apple.com/pending' }),
                        unsubscribe: async () => {
                            document.body.dataset.revoked = 'yes'
                        },
                    }
                },
            },
        }
        Object.defineProperty(navigator, 'serviceWorker', {
            value: {
                getRegistration: async () => registration,
                register: async () => registration,
                ready: Promise.resolve(registration),
            },
        })
    })
    await page.goto('/settings')
    await page.getByRole('button', { name: 'Enable notifications' }).click()
    const logout = page.waitForRequest('**/api/logout', { timeout: 5000 })
    await page.locator('header [aria-haspopup="menu"]').click()
    await page.getByRole('menuitem', { name: 'Logout' }).click()
    await logout
    await page.evaluate(() => window.dispatchEvent(new Event('grant-push')))
    await expect(page.locator('body')).toHaveAttribute('data-revoked', 'yes')
    expect(registrations).toEqual([])
})

async function mockSharedPush(tab: Page) {
    await tab.addInitScript(() => {
        Object.defineProperty(Notification, 'permission', { value: 'granted' })
        const subscription = {
            endpoint: 'https://web.push.apple.com/shared',
            options: {},
            toJSON: () => ({ endpoint: subscription.endpoint }),
            unsubscribe: async () => localStorage.removeItem('test-subscription'),
        }
        const registration = {
            pushManager: {
                getSubscription: async () => (localStorage.getItem('test-subscription') ? subscription : null),
                subscribe: async () => {
                    localStorage.setItem('test-subscription', 'active')
                    return subscription
                },
            },
        }
        Object.defineProperty(navigator, 'serviceWorker', {
            value: {
                getRegistration: async () => registration,
                register: async () => registration,
                ready: Promise.resolve(registration),
            },
        })
    })
}

test('an old tab cannot revoke a subscription enabled by a new account', async ({ page, context }) => {
    const current = await context.newPage()
    let signedIn = 42
    let registered = false
    for (const [tab, id] of [
        [page, 42],
        [current, 43],
    ] as const) {
        await setup(tab, true, false, id)
        await tab.route('**/api/settings', (route) =>
            route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
        )
        await tab.route('**/api/push-subscriptions', (route) => {
            if (route.request().postDataJSON().expected_user_id !== signedIn) return route.fulfill({ status: 412 })
            registered = true
            return route.fulfill({ status: 204 })
        })
        await tab.route('**/api/push-subscriptions/status', (route) => {
            if (route.request().postDataJSON().expected_user_id !== signedIn) return route.fulfill({ status: 412 })
            return route.fulfill({ json: { enabled: registered } })
        })
        await mockSharedPush(tab)
        signedIn = id
        await tab.goto('/settings')
        await expect(tab.getByRole('button', { name: 'Enable notifications' })).toBeEnabled()
    }
    await current.getByRole('button', { name: 'Enable notifications' }).click()
    await expect(current.getByRole('button', { name: 'Send test notification' })).toBeVisible()
    await page.getByRole('button', { name: 'Enable notifications' }).click()
    await expect(page.getByRole('button', { name: 'Reload page' })).toBeVisible()
    await page.reload()
    await expect(page.getByRole('button', { name: 'Reload page' })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Turn off', exact: true })).toHaveCount(0)
    expect(await current.evaluate(() => localStorage.getItem('test-subscription'))).toBe('active')

    await page.route('**/api/logout', (route) => {
        expect(route.request().postDataJSON()).toEqual({
            expected_user_id: 42,
            push_endpoint: 'https://web.push.apple.com/shared',
        })
        return route.fulfill({ status: 412 })
    })
    await page.locator('header [aria-haspopup="menu"]').click()
    const reload = page.waitForEvent('load', { timeout: 5000 })
    await page.getByRole('menuitem', { name: 'Logout' }).click()
    await reload
    expect(await current.evaluate(() => localStorage.getItem('test-subscription'))).toBe('active')
})

test('checking Settings in a second tab preserves a pending opt-in', async ({ page, context }) => {
    const second = await context.newPage()
    const pending = Promise.withResolvers<void>()
    for (const tab of [page, second]) {
        await setup(tab, true)
        await mockSharedPush(tab)
        await tab.route('**/api/settings', (route) =>
            route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
        )
        await tab.route('**/api/push-subscriptions/status', (route) =>
            route.fulfill({ json: { enabled: false, revoke: false } })
        )
    }
    await page.route('**/api/push-subscriptions', async (route) => {
        await pending.promise
        await route.fulfill({ status: 204 })
    })
    await page.goto('/settings')
    const put = page.waitForRequest('**/api/push-subscriptions')
    await page.getByRole('button', { name: 'Enable notifications' }).click()
    await put
    await second.goto('/settings')
    await expect(second.getByRole('button', { name: 'Enable notifications' })).toBeEnabled()
    pending.resolve()
    await expect(page.getByRole('button', { name: 'Send test notification' })).toBeVisible()
    expect(await page.evaluate(() => localStorage.getItem('test-subscription'))).toBe('active')
})

test('turning off a replaced subscription keeps a retry action on network failure', async ({ page }) => {
    await setup(page, true)
    await mockSharedPush(page)
    await page.route('**/api/settings', (route) =>
        route.fulfill({ json: { languages: ['en', 'it'], push_public_key: 'AQID' } })
    )
    let failed = false
    await page.route('**/api/push-subscriptions/status', (route) =>
        failed ? route.abort() : route.fulfill({ json: { enabled: true, revoke: false } })
    )
    await page.route('**/api/push-subscriptions', (route) => {
        if (route.request().method() === 'DELETE') {
            expect(route.request().postDataJSON().endpoint).toBe('https://web.push.apple.com/replacement')
            failed = true
            return route.fulfill({ status: 503 })
        }
        return route.fulfill({ status: 204 })
    })
    await page.goto('/settings')
    await page.getByRole('button', { name: 'Enable notifications' }).click()
    const off = page.getByRole('button', { name: 'Turn off', exact: true })
    await expect(off).toBeVisible()
    await page.evaluate(async () => {
        const original = await navigator.serviceWorker.getRegistration()
        const sub = (await original!.pushManager.getSubscription())!
        const endpoint = 'https://web.push.apple.com/replacement'
        const replacement = { ...sub, endpoint, toJSON: () => ({ endpoint }) }
        Object.assign(original!.pushManager, { getSubscription: async () => replacement })
    })
    await off.click()
    await expect(off).toBeEnabled()
    expect(failed).toBe(false)
    await off.click()
    await expect(page.getByText('Couldn’t update notifications. Please try again.')).toBeVisible()
    await expect(off).toBeEnabled()
    expect(failed).toBe(true)
})

test('logout sends a newly discovered subscription with the account even when standalone DELETE is unavailable', async ({
    page,
}) => {
    await setup(page, true)
    await mockSharedPush(page)
    await page.route('**/api/push-subscriptions', (route) => route.fulfill({ status: 503 }))
    await page.goto('/settings')
    await expect(page.locator('header [aria-haspopup="menu"]')).toBeVisible()
    await page.evaluate(() => localStorage.setItem('test-subscription', 'active'))
    const signedOut = page.waitForRequest('**/api/logout', { timeout: 5000 })
    await page.locator('header [aria-haspopup="menu"]').click()
    await page.getByRole('menuitem', { name: 'Logout' }).click()
    expect((await signedOut).postDataJSON()).toEqual({
        expected_user_id: 42,
        push_endpoint: 'https://web.push.apple.com/shared',
    })
    await expect.poll(() => page.evaluate(() => localStorage.getItem('test-subscription'))).toBeNull()
})
