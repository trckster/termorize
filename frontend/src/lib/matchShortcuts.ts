export type MatchCardShortcut = {
    label: string
    keys: string[]
    codes: string[]
    letterRange: { start: number; end: number } | null
}

type LetterShortcut = {
    letter: string
    key: string
    code: string
    start: number
    end: number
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

function getLetterShortcuts(word: string): LetterShortcut[] {
    const shortcuts: LetterShortcut[] = []
    const codes = new Set<string>()
    for (const match of word.matchAll(/\p{L}\p{M}*/gu)) {
        const letter = match[0].normalize('NFC').toLowerCase()
        const firstLetter = letter.match(/\p{L}/u)![0]
        const latinLetter = /\p{Script=Latin}/u.test(firstLetter)
            ? firstLetter.normalize('NFD').replace(/\p{M}/gu, '')
            : firstLetter
        const key = russianKeys.get(firstLetter) ?? (/^[a-z]$/.test(latinLetter) ? latinLetter : null)
        if (!key) continue

        const code = punctuationCodes[key] ?? `Key${key.toUpperCase()}`
        if (codes.has(code)) continue
        codes.add(code)
        shortcuts.push({ letter, key, code, start: match.index, end: match.index + match[0].length })
    }
    return shortcuts
}

function countLetterAssignments(candidates: LetterShortcut[][], cardIndices: number[], reserved: Set<string>): number {
    const owners = new Map<string, number>()
    function assign(cardIndex: number, visited: Set<string>): boolean {
        for (const { code } of candidates[cardIndex]!) {
            if (reserved.has(code) || visited.has(code)) continue
            visited.add(code)
            const owner = owners.get(code)
            if (owner == null || assign(owner, visited)) {
                owners.set(code, cardIndex)
                return true
            }
        }
        return false
    }

    for (const cardIndex of cardIndices) assign(cardIndex, new Set())
    return owners.size
}

export function createMatchCardShortcuts(
    cards: readonly { id: string; word: string }[]
): Record<string, MatchCardShortcut> {
    const candidates = cards.map((card) => getLetterShortcuts(card.word))
    const lengths = cards.map((card) => card.word.match(/\p{L}/gu)?.length ?? 0)
    const priority = cards.map((_, index) => index).sort((a, b) => lengths[a]! - lengths[b]! || a - b)
    const reserved = new Set<string>()
    const letters = new Map<number, LetterShortcut>()
    const maximum = countLetterAssignments(candidates, priority, reserved)

    for (const [position, cardIndex] of priority.entries()) {
        for (const candidate of candidates[cardIndex]!) {
            if (reserved.has(candidate.code)) continue
            const blocked = new Set([...reserved, candidate.code])
            const remaining = countLetterAssignments(candidates, priority.slice(position + 1), blocked)
            // Preserve the maximum number of letter shortcuts before preferring earlier letters on shorter words.
            if (letters.size + 1 + remaining !== maximum) continue
            letters.set(cardIndex, candidate)
            reserved.add(candidate.code)
            break
        }
    }

    let nextDigit = 0
    return Object.fromEntries(
        cards.map((card, index) => {
            const letter = letters.get(index)
            const digit = letter ? undefined : '0123456789'[nextDigit++]
            const keys = digit ? [digit] : []
            const codes = digit ? [`Digit${digit}`, `Numpad${digit}`] : []
            let label = digit ?? ''
            if (letter) {
                const russianLetter = [...russianKeys].find(([, key]) => key === letter.key)?.[0]
                const aliases = [...new Set([letter.letter, letter.key, ...(russianLetter ? [russianLetter] : [])])]
                keys.push(...aliases)
                codes.push(letter.code)
                label = letter.letter.toUpperCase()
            }

            return [
                card.id,
                { label, keys, codes, letterRange: letter ? { start: letter.start, end: letter.end } : null },
            ]
        })
    )
}

export function getMatchCardIdForShortcut(
    event: Pick<KeyboardEvent, 'key' | 'code'>,
    shortcuts: Record<string, MatchCardShortcut>
): string | null {
    const key = event.key.normalize('NFC').toLowerCase()
    const entries = Object.entries(shortcuts)
    return (
        entries.find(([, shortcut]) => shortcut.codes.includes(event.code))?.[0] ??
        entries.find(([, shortcut]) => shortcut.keys.includes(key))?.[0] ??
        null
    )
}
