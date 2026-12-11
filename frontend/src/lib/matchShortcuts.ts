export type MatchCardShortcut = {
    label: string
    keys: string[]
    codes: string[]
}

const russianKeys = new Map(
    Array.from('ёйцукенгшщзхъфывапролджэячсмитьбю').map((letter, index) => [
        letter,
        Array.from("`qwertyuiop[]asdfghjkl;'zxcvbnm,.")[index]!,
    ])
)
const punctuationCodes: Record<string, string> = {
    '`': 'Backquote',
    '[': 'BracketLeft',
    ']': 'BracketRight',
    ';': 'Semicolon',
    "'": 'Quote',
    ',': 'Comma',
    '.': 'Period',
}

function getInitial(word: string) {
    const firstLetter = word.normalize('NFC').toLowerCase().match(/\p{L}/u)?.[0]
    if (!firstLetter) return null

    const latinLetter = /\p{Script=Latin}/u.test(firstLetter)
        ? firstLetter.normalize('NFD').replace(/\p{M}/gu, '')
        : firstLetter
    const key = russianKeys.get(firstLetter) ?? (/^[a-z]$/.test(latinLetter) ? latinLetter : null)
    if (!key) return null

    return {
        letter: firstLetter,
        key,
        code: punctuationCodes[key] ?? `Key${key.toUpperCase()}`,
    }
}

export function createMatchCardShortcuts(
    cards: readonly { id: string; word: string }[]
): Record<string, MatchCardShortcut> {
    const initials = cards.map((card) => getInitial(card.word))
    const counts = new Map<string, number>()
    for (const initial of initials) {
        if (initial) counts.set(initial.code, (counts.get(initial.code) ?? 0) + 1)
    }

    return Object.fromEntries(
        cards.map((card, index) => {
            const digit = '0123456789'[index]
            const keys = digit ? [digit] : []
            const codes = digit ? [`Digit${digit}`, `Numpad${digit}`] : []
            const labels = digit ? [digit] : []
            const initial = initials[index]

            // Count all cards, including resolved ones, so shortcuts never change mid-round.
            if (initial && counts.get(initial.code) === 1) {
                const russianLetter = [...russianKeys].find(([, key]) => key === initial.key)?.[0]
                const aliases = [...new Set([initial.letter, initial.key, ...(russianLetter ? [russianLetter] : [])])]
                keys.push(...aliases)
                codes.push(initial.code)
                labels.push([...new Set([initial.letter, initial.key])].map((key) => key.toUpperCase()).join('/'))
            }

            return [card.id, { label: labels.join(' · '), keys, codes }]
        })
    )
}

export function getMatchCardIdForShortcut(
    event: Pick<KeyboardEvent, 'key' | 'code'>,
    shortcuts: Record<string, MatchCardShortcut>
): string | null {
    const key = event.key.toLowerCase()
    const entries = Object.entries(shortcuts)
    return (
        entries.find(([, shortcut]) => shortcut.codes.includes(event.code))?.[0] ??
        entries.find(([, shortcut]) => shortcut.keys.includes(key))?.[0] ??
        null
    )
}
