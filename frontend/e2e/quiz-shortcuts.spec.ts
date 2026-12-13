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

async function setup(page: Page, exercise: RandomExercise, locale = 'en', quizTypes?: string[]) {
    const calls = {
        questions: 0,
        ignores: 0,
        status: 'inProgress',
        audio: 0,
        answers: [] as string[],
        matches: [] as MatchPairAttempt[][],
    }
    const user = {
        id: 1,
        username: 'learner',
        guest_expires_at: null,
        settings: {
            system_language: locale,
            quiz_exercise_types: quizTypes,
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
        if (path.endsWith('/ignore-audio-language') || path.endsWith('/ignored-audio-languages/en'))
            return route.fulfill({ json: user })
        if (path === '/api/me') return route.fulfill({ json: user })
        if (path === '/api/settings') return route.fulfill({ json: { languages: ['en', 'it', 'ru'] } })
        if (path === '/api/collections/demo/practice')
            return route.fulfill({
                json: { collection_id: 'demo', collection_title: 'Practice', vocabulary_ids: ['vocabulary'] },
            })
        if (path === '/api/exercises/random' || path === '/api/collections/demo/practice/exercises') {
            calls.questions++
            return route.fulfill({ json: exercise })
        }
        if (path === '/api/exercises/by-ids')
            return route.fulfill({ json: [{ id: exercise.exercise_id, status: calls.status }] })
        if (path.endsWith('/ignore')) {
            calls.ignores++
            return route.fulfill({ json: {} })
        }
        if (path.endsWith('/pronunciation')) {
            calls.audio++
            return route.fulfill({ contentType: 'audio/mpeg', body: 'test audio' })
        }
        if (path.endsWith('/verify')) {
            calls.answers.push(route.request().postDataJSON().answer)
            if (exercise.type.startsWith('gap/')) {
                const correct = calls.answers.at(-1) === 'break the ice'
                return route.fulfill({
                    json: {
                        result: correct ? 'correct' : 'wrong',
                        correct_answer: 'break the ice',
                        knowledge: 65,
                        progress_delta: correct ? 15 : -25,
                        gap_feedback: {
                            sentence: exercise.question_word.replace('___', 'break the ice'),
                            language: 'it',
                            answer_translation: 'rompere il ghiaccio',
                        },
                    },
                })
            }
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
        await expect(apple.locator('.quiz-match-card__shortcut-letter')).toHaveText('я')
        await expect(apple.locator('.quiz-match-card__shortcut-letter')).toBeVisible()
        await expect(apple.locator('kbd')).toHaveCount(0)
        await expect(apple).toHaveAttribute('aria-keyshortcuts', 'я z')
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
        await expect(board.locator('[aria-pressed="true"]')).toHaveCount(0)
        await page.keyboard.press('0')
        await expect(board.locator('[aria-pressed="true"]')).toHaveCount(0)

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

test('exhausted letters use stable digits and work without a mouse on a narrow screen', async ({ page }, testInfo) => {
    const cards = matchCards.map((card) => ({ ...card, word: 'apple' }))
    const calls = await setup(page, { ...matchExercise, cards })
    await page.goto('/quiz')
    const board = page.getByRole('group')
    const card = (index: number) => board.getByRole('button', { name: 'apple', exact: true }).nth(index)
    await expect(board.locator('kbd')).toHaveText(Array.from('012345'))
    await expect(board.locator('.quiz-match-card__shortcut-letter')).toHaveText(Array.from('aple'))
    await page.keyboard.press('a')
    await expect(card(0)).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')

    await page.keyboard.press('Numpad0')
    await expect(card(4)).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.keyboard.press('0')
    await page.keyboard.press('1')
    await expect(card(4)).toBeDisabled()
    await expect(board.locator('kbd')).toHaveText(Array.from('012345'))
    await expect(board.locator('.quiz-match-card__shortcut-letter')).toHaveText(Array.from('aple'))
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(card(9)).toBeVisible()
    await expect(card(9).locator('kbd')).toBeVisible()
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
    await page.keyboard.type('aple2345')
    await expect.poll(() => calls.matches.length).toBe(1)
    expect(calls.matches[0]).toHaveLength(5)
})

test('short words keep their initials and later letters work in both layouts', async ({ page }, testInfo) => {
    const words = ['кот', 'cat', 'крокодил', 'crocodile', 'яблоко', 'apple', 'абрикос', 'apricot', 'море', 'sea']
    const cards = matchCards.map((card, index) => ({ ...card, word: words[index]! }))
    await setup(page, { ...matchExercise, cards })
    await page.goto('/quiz')
    const board = page.getByRole('group')
    const cat = board.getByRole('button', { name: 'cat', exact: true })
    const crocodile = board.getByRole('button', { name: 'crocodile', exact: true })
    const apricot = board.getByRole('button', { name: 'apricot', exact: true })
    await expect(cat.locator('.quiz-match-card__shortcut-letter')).toHaveText('c')
    await expect(crocodile.locator('.quiz-match-card__shortcut-letter')).toHaveText('o')
    await expect(apricot.locator('.quiz-match-card__shortcut-letter')).toHaveText('p')
    await expect(board.locator('kbd')).toHaveCount(0)
    await page.keyboard.press('c')
    await expect(cat).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.locator('main').dispatchEvent('keydown', { key: 'с', code: 'KeyC' })
    await expect(cat).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.keyboard.press('o')
    await expect(crocodile).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.locator('main').dispatchEvent('keydown', { key: 'щ', code: 'KeyO' })
    await expect(crocodile).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.keyboard.press('p')
    await expect(apricot).toHaveAttribute('aria-pressed', 'true')
    await page.keyboard.press('Escape')
    await page.locator('main').dispatchEvent('keydown', { key: 'з', code: 'KeyP' })
    await expect(apricot).toHaveAttribute('aria-pressed', 'true')
    await page.screenshot({
        path: testInfo.outputPath('matching-assigned-letters-desktop.png'),
        animations: 'disabled',
    })
    await page.setViewportSize({ width: 390, height: 844 })
    await expect(apricot.locator('.quiz-match-card__shortcut-letter')).toBeVisible()
    await expect(crocodile).toBeVisible()
    await page.screenshot({ path: testInfo.outputPath('matching-assigned-letters-mobile.png'), animations: 'disabled' })
})

for (const activation of ['Shift+Enter', 'Space', 'click']) {
    test(`audio controls keep focus when first playback starts with ${activation}`, async ({ page }) => {
        const calls = await setup(page, audioExercise)
        let finishRequest!: () => void
        const pending = new Promise<void>((resolve) => (finishRequest = resolve))
        await page.route('**/pronunciation', async (route) => {
            calls.audio++
            await pending
            return route.fulfill({ contentType: 'audio/mpeg', body: 'test audio' })
        })
        await page.goto('/quiz')
        const input = page.getByRole('textbox')
        const audio = page.locator('button[aria-keyshortcuts="Shift+Enter"]')
        await input.fill('una foresta')
        await audio.focus()
        if (activation === 'click') {
            await audio.click()
        } else {
            await page.keyboard.press(activation)
        }
        try {
            await expect(audio).toBeDisabled()
            await expect(input).toBeFocused()
        } finally {
            finishRequest()
        }
        await expect(audio).toHaveAttribute('aria-pressed', 'true')
        await page.keyboard.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'false')
        await page.keyboard.press('Shift+Enter')
        await expect(audio).toHaveAttribute('aria-pressed', 'true')
        await expect(input).toHaveValue('una foresta')
        expect(calls.audio).toBe(1)
        expect(calls.answers).toEqual([])
    })
}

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

const gapExercise: RandomExercise = {
    exercise_id: 'gap',
    type: 'gap/choice',
    question_word: 'Everyone was tense at the meeting, so Alex told a joke to ___.',
    language: 'en',
    answer_language: 'en',
    show_ignore_language_suggestion: false,
    options: ['break the ice', 'bite the bullet', 'cut corners', 'hit the sack'],
}
const completedGap = gapExercise.question_word.replace('___', 'break the ice')

test('Fill the Gap shows four choices, accepts a shortcut and keeps the correction visible', async ({ page }) => {
    const calls = await setup(page, gapExercise)
    await page.goto('/quiz')
    const choices = page.getByRole('group', { name: 'Choose the missing word or expression.' }).getByRole('button')
    await expect(choices).toHaveCount(4)
    await expect(page.getByText(gapExercise.question_word)).toBeVisible()
    await expect(page.getByRole('textbox')).toHaveCount(0)
    await page.keyboard.press('2')
    await expect(page.getByText('Wrong', { exact: true })).toBeVisible()
    expect(calls.answers).toEqual(['bite the bullet'])
    await expect(page.getByText('rompere il ghiaccio', { exact: false })).toBeVisible()
    await page.reload()
    await page.getByText(completedGap).click()
    expect(calls.questions).toBe(1)
    await page.getByRole('button', { name: 'Continue' }).click()
    await expect(choices).toHaveCount(4)
    await choices.first().click()
    await expect(page.getByText('Correct!', { exact: true })).toBeVisible()
    expect(calls.answers).toEqual(['bite the bullet', 'break the ice'])
})

const expectQuizCentered = async (page: Page) => {
    const offset = await page.locator('main > div:last-child > div:first-child').evaluate((content) => {
        const { top, bottom } = content.getBoundingClientRect()
        const headerBottom = content.parentElement!.getBoundingClientRect().top
        return Math.abs(top - headerBottom - (window.innerHeight - bottom))
    })
    expect(offset).toBeLessThan(2)
}

test('Fill the Gap accepts a typed reply in mobile collection practice without exposing the answer', async ({
    page,
}) => {
    await page.setViewportSize({ width: 375, height: 720 })
    const calls = await setup(page, { ...gapExercise, type: 'gap/typed', options: [] }, 'ru')
    await page.goto('/collections/demo/practice')
    await expect(page.getByText('Введите пропущенное слово или выражение.')).toBeVisible()
    await expect(page.getByText(gapExercise.question_word)).toBeVisible()
    await expect(page.getByText('break the ice')).toHaveCount(0)
    const input = page.getByRole('textbox')
    await expect(input).toBeFocused()
    await expect(input).toHaveAttribute('lang', 'en')
    await input.fill('break the')
    await page.reload()
    await expect(input).toHaveValue('break the')
    expect(calls.questions).toBe(1)
    await input.fill('break the ice')
    await input.press('Enter')
    await expect(page.getByText('Правильно!', { exact: true })).toBeVisible()
    await expect(page.getByText(completedGap)).toBeVisible()
    await expect(page.getByRole('button', { name: 'Продолжить' })).toBeVisible()
    await expectQuizCentered(page)
    expect(calls.answers).toEqual(['break the ice'])
})

test('quiz progress stays steady while the next question loads and the label rotates', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await setup(page, audioExercise)
    await page.goto('/quiz')
    const input = page.getByRole('textbox')
    await expect(input).toBeVisible()
    await expectQuizCentered(page)
    const progress = page.getByRole('progressbar')
    await expect(progress).toHaveAttribute('aria-valuenow', '10')

    let release!: () => void
    const pending = new Promise<void>((resolve) => (release = resolve))
    await page.route('**/api/exercises/random*', async (route) => {
        await pending
        await route.fallback()
    })
    await input.fill('una foresta')
    await input.press('Enter')
    await expect(input).toBeHidden()
    expect(await progress.getAttribute('aria-valuenow')).toBe('10')

    const label = page.locator('main [aria-hidden="true"][lang]')
    await expect(label).toHaveText('Loading question…')
    await expectQuizCentered(page)
    await expect(progress).toHaveAttribute('aria-valuenow', '10')
    await expect(label).not.toHaveAttribute('lang', 'en')
    await expect(label.locator('span').first()).toBeVisible()
    await expect(label.locator('span')).toHaveCount(0)
    await expect(progress).toHaveAttribute('aria-valuenow', '10')
    release()
    await expect(input).toBeVisible()
    await expect(progress).toHaveAttribute('aria-valuenow', '20')
})

for (const path of ['/quiz', '/collections/demo/practice']) {
    test(`reload preserves the question and draft on ${path}`, async ({ page }) => {
        const calls = await setup(page, audioExercise)
        await page.goto(path)
        const input = page.getByRole('textbox')
        await input.fill('una fore')
        await page.reload()
        await expect(input).toHaveValue('una fore')
        expect(calls.questions).toBe(1)
        expect(calls.ignores).toBe(0)
        calls.status = 'ignored'
        await page.reload()
        await expect(input).toHaveValue('')
        expect(calls.questions).toBe(2)
    })
}

test('reload keeps resolved pairs and their attempts', async ({ page }) => {
    const calls = await setup(page, matchExercise)
    await page.goto('/quiz')
    const card = (name: string) => page.getByRole('group').getByRole('button', { name, exact: true })
    for (const [index, words] of pairs.entries()) {
        for (const word of words) await card(word).click()
        if (index === pairs.length - 1) break
        await expect(card(words[0]!)).toBeDisabled()
        if (index === 0) {
            await page.reload()
            await expect(card(words[0]!)).toBeDisabled()
        }
    }
    await expect.poll(() => calls.matches[0]?.length).toBe(pairs.length)
    expect(calls.questions).toBe(1)
})

test('reload keeps chosen letters and advances from feedback only once', async ({ page }) => {
    const calls = await setup(page, { ...audioExercise, type: 'characters/direct', options: ['a', 'b', 'c'] })
    await page.goto('/quiz')
    const letter = (name: string) => page.getByRole('group').getByRole('button', { name, exact: true })
    await letter('b').click()
    await page.reload()
    await expect(letter('b')).toBeDisabled()
    await letter('a').click()
    await letter('c').click()
    await expect(letter('c')).toBeHidden()
    await page.reload()
    await expect(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '20')
    expect(calls.answers).toEqual(['bac'])
    expect(calls.questions).toBe(2)
})

test('matching as the only enabled type advances collection practice', async ({ page }) => {
    const calls = await setup(page, matchExercise, 'en', ['match/pairs'])
    calls.status = 'completed'
    await page.goto('/collections/demo/practice')
    await expect(page.getByText('1 / 1', { exact: true })).toBeVisible()
    for (const key of 'zauplhkfvs') {
        await page.locator('main').dispatchEvent('keydown', { key, code: 'Key' + key.toUpperCase() })
    }
    await expect.poll(() => calls.matches.length).toBe(1)
    await expect(page.getByRole('button', { name: 'Practice again' })).toBeVisible()
    await expect(page.getByText('1 / 1', { exact: true })).toBeVisible()
    expect(calls.questions).toBe(1)
})

test('undoing an ignored language retries an audio-only quiz without the temporary exclusion', async ({ page }) => {
    const calls = await setup(page, { ...audioExercise, show_ignore_language_suggestion: true }, 'en', [
        'audio/direct',
        'audio/reversed',
    ])
    let excluded = 0
    await page.route('/api/exercises/random', (route) => {
        if (!route.request().postDataJSON().exclude_audio) return route.fallback()
        excluded++
        return route.fulfill({ status: 422, json: { error: 'no exercise type available' } })
    })
    await page.goto('/quiz')
    await page.getByText(/Don't send me audio/).click()
    await page.getByText(/Undo: remove/).click()
    await expect.poll(() => calls.questions).toBe(2)
    expect(excluded).toBe(1)
})

test('starting practice from a streak returns to updated statistics', async ({ page }) => {
    const calls = await setup(page, audioExercise, 'ru')
    await page.route('/api/exercises/statistics', (route) => {
        const solved = calls.answers.length > 0
        return route.fulfill({
            json: {
                streak: { current: solved ? 5 : 4, best: 11 },
                vocabulary_learning: { not_started: 1, beginning: 0, developing: 0, confident: 0, mastered: 0 },
                in_progress: 0,
                done: solved ? 16 : 15,
                failed: 1,
                ignored: 0,
                vocabulary_activity: [],
                exercise_activity: Array.from({ length: 8 }, (_, i) => ({
                    date: `2026-03-0${i + 1}`,
                    completed: Number(i >= 3 && (i < 7 || solved)),
                    failed: Number(i === 7),
                })),
            },
        })
    })
    await page.goto('/statistics')
    const streak = page.getByRole('region', { name: 'Серия' })
    await expect(streak).toContainText('4 дня')
    await expect(streak.getByRole('listitem')).toHaveCount(7)
    await streak.getByRole('link', { name: 'Начать тест' }).click()
    await page.getByRole('textbox').fill('una foresta')
    await page.getByRole('button', { name: 'Ответить' }).click()
    await expect.poll(() => calls.answers.length).toBe(1)
    await page.getByRole('button', { name: 'Отмена' }).click()
    await expect(streak).toContainText('5 дней')
    await expect(streak).toContainText('Сегодняшний день засчитан')
    await expect(streak.getByRole('link')).toHaveCount(0)
})

test('plays the visible prompt without submitting or clearing a typed answer', async ({ page }) => {
    const calls = await setup(page, {
        ...audioExercise,
        type: 'basic/reversed',
        question_word: 'carta',
        question_word_id: 'prompt',
        audio_word_id: null,
        language: 'it',
        answer_language: 'en',
    })
    await page.goto('/quiz')
    const input = page.getByRole('textbox')
    await input.fill('pap')
    const play = page.getByRole('button', { name: 'Play audio' })
    const request = page.waitForRequest('**/words/prompt/pronunciation')
    await play.click()
    await request
    await expect(page.getByRole('button', { name: 'Pause audio' })).toBeVisible()
    await input.press('Shift+Enter')
    await expect(play).toBeVisible()
    await play.press('Enter')
    await expect(page.getByRole('button', { name: 'Pause audio' })).toBeVisible()
    await expect(input).toHaveValue('pap')
    expect(calls.answers).toEqual([])
})
