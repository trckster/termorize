import { expect, test } from '@playwright/test'
import { aiUseCases } from '../src/lib/aiUseCases'

test('admin tests an unsaved candidate, compares results, and saves only the selected task', async ({
    page,
}, testInfo) => {
    const user = {
        id: 1,
        username: 'admin',
        name: 'Admin',
        is_admin: true,
        guest_expires_at: null,
        settings: {
            system_language: 'en',
            main_learning_language: 'it',
            time_zone: 'Europe/Rome',
            telegram: { bot_enabled: true },
        },
    }
    const kinds: Record<string, string> = { classification: 'decisions', speech: 'speech', speech_fallback: 'speech' }
    const endpoints: Record<string, string> = {
        text: '/api/v1/chat/completions',
        speech: '/api/v1/audio/speech',
        decisions: '/api/v1/decisions',
    }
    const cases = Object.keys(aiUseCases).map((id) => ({
        id,
        kind: kinds[id] ?? 'text',
        endpoint: endpoints[kinds[id] ?? 'text'],
        pcm_models: kinds[id] === 'speech' ? ['test/speech-one'] : undefined,
    }))
    const settings = cases.map((item) => ({
        use_case: item.id,
        model: `test/${item.kind}-one`,
        reasoning: '',
        voice: item.kind === 'speech' ? 'Voice' : '',
        response_format: item.kind === 'speech' ? 'mp3' : '',
        language_prompt: false,
        custom: false,
        updated_at: '',
    }))
    const catalog = ['text', 'speech', 'decisions'].flatMap((kind) =>
        ['one', 'two'].map((suffix) => ({
            id: `test/${kind}-${suffix}`,
            name: `${kind} ${suffix}`,
            architecture: { input_modalities: ['text'], output_modalities: [kind] },
            endpoints: [endpoints[kind]],
            supported_parameters: kind === 'text' ? ['response_format', 'reasoning'] : [],
            supported_voices: kind === 'speech' ? ['Voice'] : null,
            pricing: { prompt: '0.000001', completion: '0.000005' },
        }))
    )
    catalog.push({ ...catalog[0], id: 'test/batch-only', name: 'Batch only', endpoints: ['/api/v1/batches'] })
    const writes: { path: string; body: Record<string, unknown> }[] = []
    const tests: {
        setting: { model: string; reasoning: string }
        input: { language: string; description: string; previous_sentences: string[] }
    }[] = []
    let failTest = false
    await page.route('https://telegram.org/js/telegram-web-app.js', (route) => route.fulfill({ body: '' }))
    await page.route('/api/**', (route) => {
        const path = new URL(route.request().url()).pathname
        if (path === '/api/me') return route.fulfill({ json: user })
        if (path === '/api/settings')
            return route.fulfill({ json: { languages: ['en', 'ru', 'it', 'de', 'es', 'fr', 'pl', 'tr', 'pt', 'uk'] } })
        if (path === '/api/admin/ai/models') return route.fulfill({ json: catalog })
        if (path === '/api/admin/ai/settings') return route.fulfill({ json: { use_cases: cases, settings } })
        if (path.startsWith('/api/admin/ai/test/')) {
            const body = route.request().postDataJSON()
            tests.push(body)
            return route.fulfill({
                json: {
                    model: body.setting.model,
                    duration_ms: 1250,
                    request: {
                        model: body.setting.model,
                        messages: [{ role: 'system', content: 'Production prompt from backend' }],
                    },
                    usage: path.endsWith('/classification')
                        ? { input_tokens: 51, output_tokens: 7, cost: 0.000003 }
                        : {
                              prompt_tokens: 100,
                              completion_tokens: 20,
                              completion_tokens_details: { reasoning_tokens: 5 },
                              cost: 0.0002,
                          },
                    ...(failTest
                        ? { error: 'Provider rejected this reasoning effort.' }
                        : { output: { description: 'Descrive qualcosa che non soddisfa le aspettative.' } }),
                },
            })
        }
        if (path.startsWith('/api/admin/ai/settings/')) {
            const body = route.request().postDataJSON()
            writes.push({ path, body })
            const id = path.split('/').at(-1)
            const index = settings.findIndex((item) => item.use_case === id)
            settings[index] = { ...body, use_case: id, custom: true }
            return route.fulfill({ json: settings[index] })
        }
        return route.fulfill({ json: {} })
    })
    await page.goto('/admin/ai')
    await expect(page.getByRole('heading', { name: 'AI models', exact: true })).toBeVisible()
    await expect(page.getByRole('navigation', { name: 'AI tasks' }).getByRole('button')).toHaveCount(10)
    await expect(page.getByLabel('Candidate model').getByRole('option', { name: 'Batch only' })).toHaveCount(0)
    await page.getByLabel('Candidate model').selectOption('test/text-two')
    await page.getByLabel('Reasoning effort').selectOption('low')
    expect(tests).toHaveLength(0)
    expect(writes).toHaveLength(0)
    await page.getByRole('button', { name: 'Run paid test' }).click()
    await expect(page.getByRole('region', { name: 'Test results' }).getByRole('article')).toHaveCount(1)
    expect(tests[0].setting).toMatchObject({ model: 'test/text-two', reasoning: 'low' })
    expect(tests[0].input.language).toBe('it')
    expect(writes).toHaveLength(0)
    await expect(page.getByText('In use:', { exact: false })).toContainText('test/text-one')
    await expect(page.getByRole('region', { name: 'Test results' })).toContainText('1.25 s')
    await expect(page.getByRole('region', { name: 'Test results' })).toContainText('$0.000200')
    await page.getByText('Prompt and request sent to OpenRouter').click()
    await expect(page.getByText('Production prompt from backend', { exact: false })).toBeVisible()
    await page.getByRole('button', { name: 'Clue checks', exact: true }).click()
    await expect(page.getByLabel('Candidate model')).toHaveValue('test/text-one')
    await page.getByRole('button', { name: 'Word clues (unsaved)', exact: true }).click()
    await expect(page.getByLabel('Candidate model')).toHaveValue('test/text-two')
    failTest = true
    await page.getByRole('button', { name: 'Run paid test' }).click()
    await expect(page.getByText('Provider rejected this reasoning effort.')).toBeVisible()
    await expect(page.getByRole('region', { name: 'Test results' }).getByRole('article')).toHaveCount(2)
    await page.getByRole('button', { name: 'Save for this task' }).click()
    await expect(page.getByText('Saved. New requests will use these settings.')).toBeVisible()
    expect(writes).toHaveLength(1)
    expect(writes[0].path).toBe('/api/admin/ai/settings/description_generation')
    expect(settings.find((s) => s.use_case === 'description_validation')?.model).toBe('test/text-one')
    await page.getByRole('button', { name: 'Gap exercises', exact: true }).click()
    const previousSentences = page.getByLabel('Previous sentences (one per line, up to 10)')
    await previousSentences.fill('First sentence.')
    await previousSentences.press('End')
    await previousSentences.press('Enter')
    await previousSentences.pressSequentially('Second sentence.')
    await previousSentences.press('Enter')
    await expect(previousSentences).toHaveValue('First sentence.\nSecond sentence.\n')
    await page.getByRole('button', { name: 'Run paid test' }).click()
    await expect(page.getByRole('region', { name: 'Test results' }).getByRole('article')).toHaveCount(1)
    expect(tests.at(-1)?.input.previous_sentences).toEqual(['First sentence.', 'Second sentence.'])
    await page.getByRole('button', { name: 'Word categories', exact: true }).click()
    await page.getByRole('button', { name: 'Run paid test' }).click()
    await expect(page.getByRole('region', { name: 'Test results' })).toContainText('51 input tokens')
    await expect(page.getByRole('region', { name: 'Test results' })).toContainText('7 output tokens')
    await page.getByRole('button', { name: 'Pronunciation', exact: true }).click()
    await expect(page.getByLabel('Provider audio format').getByRole('option', { name: /PCM/ })).toHaveCount(1)
    await page.getByLabel('Candidate model').selectOption('test/speech-two')
    await expect(page.getByLabel('Provider audio format').getByRole('option', { name: /PCM/ })).toHaveCount(0)
    await expect(page.getByLabel('Provider audio format')).toHaveValue('mp3')
    await page.getByLabel('Candidate model').selectOption('test/speech-one')
    await page.getByRole('button', { name: 'Word clues', exact: true }).click()
    await page.mouse.move(0, 0)
    await page.evaluate(() => window.scrollTo(0, 0))
    await page.screenshot({ path: testInfo.outputPath('admin-ai-desktop.png'), fullPage: true, animations: 'disabled' })
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(page.getByLabel('Candidate model')).toBeVisible()
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390)
    await page.screenshot({ path: testInfo.outputPath('admin-ai-mobile.png'), fullPage: true, animations: 'disabled' })
    await page.reload()
    await expect(page.getByLabel('Candidate model')).toHaveValue('test/text-two')
    await expect(page.getByLabel('Reasoning effort')).toHaveValue('low')
})

test('a non-admin cannot open model configuration', async ({ page }) => {
    const requested: string[] = []
    await page.route('https://telegram.org/js/telegram-web-app.js', (route) => route.fulfill({ body: '' }))
    await page.route('/api/**', (route) => {
        const path = new URL(route.request().url()).pathname
        requested.push(path)
        if (path === '/api/me')
            return route.fulfill({
                json: { id: 1, is_admin: false, settings: { system_language: 'en', telegram: {} } },
            })
        return route.fulfill({ json: {} })
    })
    await page.goto('/admin/ai')
    await expect(page).toHaveURL(/\/translation$/)
    expect(requested.some((path) => path.startsWith('/api/admin/ai'))).toBe(false)
})
