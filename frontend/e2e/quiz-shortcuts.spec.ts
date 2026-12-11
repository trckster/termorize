import { expect, test, type Page } from '@playwright/test'
import type { ExerciseMatchCard, MatchPairAttempt, RandomExercise } from '../src/api/exercises'

const audioExercise: RandomExercise = {
    exercise_id: 'exercise',
    type: 'audio/direct',
    question_word: '',
    language: 'en',
    answer_language: 'it',
    audio_word_id: 'word',
    show_ignore_language_suggestion: false,
    options: [],
}
const pairs = [
    ['яблоко', 'apple'],
    ['груша', 'pear'],
    ['дом', 'house'],
    ['лес', 'forest'],
    ['море', 'sea'],
]
const matchCards: ExerciseMatchCard[] = pairs.flatMap((words, index) =>
    words.map((word, side) => ({
        id: `card-${index * 2 + side}`,
        vocabulary_id: `vocabulary-${index}`,
        word,
        language: side === 0 ? 'ru' : 'en',
        side: side === 0 ? 'original' : 'translation',
    }))
)
const matchExercise: RandomExercise = { ...audioExercise, type: 'match/pairs', cards: matchCards }

async function setup(page: Page, exercise: RandomExercise, locale = 'en') {
    const calls = { audio: 0, answers: [] as string[], matches: [] as MatchPairAttempt[][] }
    const user = {
        id: 1,
        username: 'learner',
        guest_expires_at: null,
        settings: {
            system_language: locale,
            translation_source_language: 'en',
            translation_target_language: 'it',
            ignored_audio_languages: [],
            ignored_description_languages: [],
            telegram: { daily_questions_schedule: [] },
        },
    }
    // Keep playback deterministic while exercising the real pronunciation component and fetch.
    await page.addInitScript(() => {
        class TestAudio extends EventTarget {
            paused = true
            ended = false
            currentTime = 0
            duration = 10
            async play() {
                this.paused = false
            }
            pause() {
                this.paused = true
                this.dispatchEvent(new Event('pause'))
            }
            removeAttribute() {}
            load() {}
        }
        Object.defineProperty(window, 'Audio', { value: TestAudio })
    })
    await page.route('https://telegram.org/js/telegram-web-app.js', (route) => route.fulfill({ body: '' }))
    await page.route('/api/**', async (route) => {
        const path = new URL(route.request().url()).pathname
        if (path === '/api/me') return route.fulfill({ json: user })
        if (path === '/api/settings') return route.fulfill({ json: { languages: ['en', 'it', 'ru'] } })
        if (path === '/api/collections/demo/practice')
            return route.fulfill({
                json: { collection_id: 'demo', collection_title: 'Practice', vocabulary_ids: ['vocabulary'] },
            })
        if (path === '/api/exercises/random' || path === '/api/collections/demo/practice/exercises')
            return route.fulfill({ json: exercise })
        if (path.endsWith('/pronunciation')) {
            calls.audio++
            return route.fulfill({ contentType: 'audio/mpeg', body: 'test audio' })
        }
        if (path.endsWith('/verify')) {
            calls.answers.push(route.request().postDataJSON().answer)
            return route.fulfill({
                json: { result: 'correct', correct_answer: 'una foresta', knowledge: 0.5, progress_delta: 1 },
            })
        }
        if (path.endsWith('/match-pairs/complete')) {
            calls.matches.push(route.request().postDataJSON().attempts)
            return route.fulfill({
                json: {
                    status: 'completed',
                    results: pairs.map((_, index) => ({ id: `vocabulary-${index}`, exercise_result: 'correct' })),
                },
            })
        }
        return route.fulfill({ status: 404 })
    })
    return calls
}

for (const locale of ['en', 'ru']) {
    test(`Shift+Enter plays and pauses without submitting the answer (${locale})`, async ({ page }, testInfo) => {
        await page.emulateMedia({ colorScheme: locale === 'ru' ? 'dark' : 'light' })
        const calls = await setup(
            page,
            { ...audioExercise, type: locale === 'ru' ? 'audio/reversed' : 'audio/direct' },
            locale
        )
        await page.goto(locale === 'ru' ? '/collections/demo/practice' : '/quiz')
        const input = page.getByRole('textbox')
        const audio = page.locator('button[aria-keyshortcuts="Shift+Enter"]')
        const playLabel = locale === 'ru' ? 'Воспроизвести аудио' : 'Play audio'
        const pauseLabel = locale === 'ru' ? 'Приостановить аудио' : 'Pause audio'
        await expect(audio).toHaveAccessibleName(playLabel)
        await expect(audio).toHaveAttribute('title', `${playLabel} (Shift+Enter)`)
        await expect(audio.locator('kbd')).toBeVisible()
        await expect(
            page.getByText(locale === 'ru' ? 'Воспроизвести / приостановить аудио' : 'Play / pause audio', {
                exact: true,
            })
        ).toBeVisible()
        await page.screenshot({ path: testInfo.outputPath('audio-desktop.png') })

        await input.fill('una foresta')
        await input.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'true')
        await expect(audio).toHaveAccessibleName(pauseLabel)
        await expect(input).toBeFocused()
        for (const extra of [
            { repeat: true },
            { isComposing: true },
            { ctrlKey: true },
            { altKey: true },
            { metaKey: true },
        ]) {
            await input.dispatchEvent('keydown', { key: 'Enter', code: 'Enter', shiftKey: true, ...extra })
            await expect(audio).toHaveAttribute('aria-pressed', 'true')
        }
        await input.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'false')
        await audio.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'true')
        await audio.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'false')
        await expect(input).toHaveValue('una foresta')
        expect(calls.audio).toBe(1)
        expect(calls.answers).toEqual([])

        await input.press('Enter')
        await expect.poll(() => calls.answers).toEqual(['una foresta'])
        await expect(audio).toHaveCount(0)
    })

    test(`matching can be completed using both keyboard layouts (${locale})`, async ({ page }, testInfo) => {
        await page.emulateMedia({ colorScheme: locale === 'ru' ? 'dark' : 'light' })
        const calls = await setup(page, matchExercise, locale)
        await page.goto('/quiz')
        const board = page.getByRole('group')
        const apple = board.getByRole('button', { name: 'яблоко', exact: true })
        await expect(apple.locator('kbd')).toHaveText('0 · Я/Z')
        await expect(apple).toHaveAttribute('aria-keyshortcuts', '0 я z')
        await expect(page.getByText(locale === 'ru' ? '0–9 / буквы' : '0–9 / letters')).toBeVisible()
        await page.screenshot({ path: testInfo.outputPath('matching-desktop.png') })

        await page.keyboard.press('z')
        await expect(apple).toHaveAttribute('aria-pressed', 'true')
        for (const extra of [{ repeat: true }, { isComposing: true }, { ctrlKey: true }]) {
            await apple.dispatchEvent('keydown', { key: 'z', code: 'KeyZ', ...extra })
            await expect(apple).toHaveAttribute('aria-pressed', 'true')
        }
        await page.keyboard.press('Escape')
        await expect(apple).toHaveAttribute('aria-pressed', 'false')
        await page.keyboard.press('Numpad0')
        await expect(apple).toHaveAttribute('aria-pressed', 'true')
        await page.keyboard.press('0')
        await expect(apple).toHaveAttribute('aria-pressed', 'false')

        const keys = 'zauplhkfvs'
        const russianKeys = 'яфгздрламы'
        for (let index = 0; index < keys.length; index++) {
            await page.locator('main').dispatchEvent('keydown', {
                key: locale === 'ru' ? russianKeys[index] : keys[index],
                code: `Key${keys[index].toUpperCase()}`,
            })
        }
        await expect.poll(() => calls.matches.length).toBe(1)
        expect(calls.matches[0]).toEqual(
            pairs.map((_, index) => ({ first_card_id: `card-${index * 2}`, second_card_id: `card-${index * 2 + 1}` }))
        )
    })
}

test('duplicate initials use stable digits and work without a mouse on a narrow screen', async ({ page }, testInfo) => {
    const cards = matchCards.map((card, index) => ({ ...card, word: `apple ${index}` }))
    const calls = await setup(page, { ...matchExercise, cards })
    await page.goto('/quiz')
    const board = page.getByRole('group')
    await expect(board.locator('kbd')).toHaveText(Array.from('0123456789'))
    await page.keyboard.press('a')
    await expect(board.locator('[aria-pressed="true"]')).toHaveCount(0)

    await page.keyboard.press('0')
    await page.keyboard.press('1')
    await expect(board.getByRole('button', { name: 'apple 0', exact: true })).toBeDisabled()
    await expect(board.locator('kbd')).toHaveText(Array.from('0123456789'))
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(board.getByRole('button', { name: 'apple 9', exact: true })).toBeVisible()
    await expect
        .poll(() =>
            board.getByRole('button').evaluateAll((buttons) =>
                buttons.every((button) => {
                    const rect = button.getBoundingClientRect()
                    return rect.left >= 0 && rect.right <= window.innerWidth
                })
            )
        )
        .toBe(true)
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true)
    await page.screenshot({ path: testInfo.outputPath('matching-mobile.png') })
    await page.keyboard.type('23456789')
    await expect.poll(() => calls.matches.length).toBe(1)
    expect(calls.matches[0]).toHaveLength(5)
})

test('audio shortcut ignores loading and can retry a failed audio request', async ({ page }) => {
    const calls = await setup(page, audioExercise)
    let finishRequest!: () => void
    const pending = new Promise<void>((resolve) => (finishRequest = resolve))
    let requests = 0
    await page.route('**/pronunciation', async (route) => {
        if (++requests === 1) {
            await pending
            return route.fulfill({ status: 503 })
        }
        return route.fulfill({ contentType: 'audio/mpeg', body: 'test audio' })
    })
    await page.goto('/quiz')
    const input = page.getByRole('textbox')
    const audio = page.locator('button[aria-keyshortcuts="Shift+Enter"]')
    await input.fill('answer')
    await input.press('Shift+Enter')
    await expect(audio).toBeDisabled()
    await input.press('Shift+Enter')
    expect(requests).toBe(1)
    finishRequest()
    await expect(audio).toBeEnabled()
    await expect(audio).toHaveAttribute('title', 'Unable to play audio. Try again. (Shift+Enter)')
    await input.press('Shift+Enter')
    await expect(audio).toHaveAttribute('aria-pressed', 'true')
    expect(requests).toBe(2)
    expect(calls.answers).toEqual([])
})
