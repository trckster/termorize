import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createMatchCardShortcuts, getMatchCardIdForShortcut } from './matchShortcuts.ts'

const cards = (...words) => words.map((word, index) => ({ id: `card-${index}`, word }))
const find = (shortcuts, key, code = '') => getMatchCardIdForShortcut({ key, code }, shortcuts)

test('only words without a letter shortcut get consecutive digits', () => {
    const shortcuts = createMatchCardShortcuts(cards(...Array(10).fill('apple')))
    for (let index = 0; index < 6; index++) {
        const digit = String(index)
        assert.equal(find(shortcuts, digit), `card-${index + 4}`)
        assert.equal(find(shortcuts, 'Unidentified', `Digit${digit}`), `card-${index + 4}`)
        assert.equal(find(shortcuts, 'Unidentified', `Numpad${digit}`), `card-${index + 4}`)
    }
    for (let index = 0; index < 4; index++) {
        const shortcut = shortcuts[`card-${index}`]
        assert.ok(shortcut.keys.every((key) => !/^\d$/.test(key)))
        assert.ok(shortcut.codes.every((code) => !/^(?:Digit|Numpad)/.test(code)))
    }
    for (const digit of '6789') {
        assert.equal(find(shortcuts, digit), null)
        assert.equal(find(shortcuts, 'Unidentified', `Numpad${digit}`), null)
    }
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['A', 'P', 'L', 'E', '0', '1', '2', '3', '4', '5']
    )
})

test('all ten digits and numpad keys work when no word has a supported letter', () => {
    const shortcuts = createMatchCardShortcuts(cards(...Array(10).fill('東京')))
    for (let index = 0; index < 10; index++) {
        const digit = String(index)
        assert.equal(shortcuts[`card-${index}`].label, digit)
        assert.equal(find(shortcuts, digit), `card-${index}`)
        assert.equal(find(shortcuts, 'Unidentified', `Digit${digit}`), `card-${index}`)
        assert.equal(find(shortcuts, 'Unidentified', `Numpad${digit}`), `card-${index}`)
    }
})

test('Russian initials work with both layouts and the physical key', () => {
    const russian = Array.from('ёйцукенгшщзхъфывапролджэячсмитьбю')
    const english = Array.from("`qwertyuiop[]asdfghjkl;'zxcvbnm,.")
    for (let index = 0; index < russian.length; index++) {
        const shortcuts = createMatchCardShortcuts(cards(`${russian[index]}слово`))
        assert.equal(find(shortcuts, russian[index]), 'card-0')
        assert.equal(find(shortcuts, english[index].toUpperCase()), 'card-0')
        assert.equal(find(shortcuts, 'Unidentified', shortcuts['card-0'].codes.at(-1)), 'card-0')
    }

    const shortcuts = createMatchCardShortcuts(cards('Яблоко', 'pear'))
    assert.equal(shortcuts['card-0'].label, 'Я')
    assert.equal(shortcuts['card-1'].label, 'P')
    assert.equal(find(shortcuts, 'z', 'KeyZ'), 'card-0')
    assert.equal(find(shortcuts, 'я', 'KeyZ'), 'card-0')
    assert.equal(find(shortcuts, 'з', 'KeyP'), 'card-1')
})

test('conflicting initials use later letters on different physical keys', () => {
    const shortcuts = createMatchCardShortcuts(cards('apple', 'apricot', 'яблоко', 'zebra'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['A', 'P', 'Б', 'Z']
    )
    assert.equal(find(shortcuts, 'a'), 'card-0')
    assert.equal(find(shortcuts, 'ф'), 'card-0')
    assert.equal(find(shortcuts, 'p'), 'card-1')
    assert.equal(find(shortcuts, 'б'), 'card-2')
    assert.equal(find(shortcuts, ','), 'card-2')
    assert.equal(find(shortcuts, 'я'), 'card-3')
    assert.equal(find(shortcuts, 'z'), 'card-3')
    assert.deepEqual(shortcuts['card-2'].letterRange, { start: 1, end: 2 })
})

test('short words keep earlier letters even when longer words come first', () => {
    const shortcuts = createMatchCardShortcuts(cards('crocodile', 'antelope', 'tortoise', 'cat'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['R', 'A', 'T', 'C']
    )
    assert.equal(find(shortcuts, 'c'), 'card-3')
    assert.equal(find(shortcuts, 'с'), 'card-3')
    assert.equal(find(shortcuts, 'r'), 'card-0')
    assert.deepEqual(shortcuts['card-0'].letterRange, { start: 1, end: 2 })
})

test('reassigns other words instead of using an avoidable digit', () => {
    const shortcuts = createMatchCardShortcuts(cards('ab', 'bc', 'cd', 'ac'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['A', 'B', 'D', 'C']
    )
    assert.ok(Object.values(shortcuts).every(({ letterRange }) => letterRange != null))

    const constrained = createMatchCardShortcuts(cards('bc', 'ab', 'a'))
    assert.deepEqual(
        Object.values(constrained).map(({ label }) => label),
        ['C', 'B', 'A']
    )
})

test('only falls back to digits when distinct physical letter keys are exhausted', () => {
    const shortcuts = createMatchCardShortcuts(cards('a', 'a', 'a', 'b', 'b', 'ab'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['A', '0', '1', 'B', '2', '3']
    )
    assert.equal(shortcuts['card-1'].letterRange, null)
    assert.deepEqual(shortcuts['card-1'].keys, ['0'])
})

test('repeated letters and mixed-layout aliases do not create extra available keys', () => {
    const shortcuts = createMatchCardShortcuts(cards('aф', 'фa', 'aaaa'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['A', '0', '1']
    )
    assert.equal(find(shortcuts, 'ф'), 'card-0')
    assert.equal(find(shortcuts, 'a'), 'card-0')
})

test('letter ranges preserve original punctuation, Unicode offsets and combining accents', () => {
    const word = '🙂 “E\u0301cole”'
    const shortcuts = createMatchCardShortcuts(cards(word))
    const { start, end } = shortcuts['card-0'].letterRange
    assert.equal(word.slice(start, end), 'E\u0301')
    assert.equal(shortcuts['card-0'].label, 'É')
    assert.equal(find(shortcuts, 'e\u0301'), 'card-0')
    assert.equal(word.slice(0, start) + word.slice(start, end) + word.slice(end), word)
})

test('words without supported letters retain a digit without a letter range', () => {
    const shortcuts = createMatchCardShortcuts(cards('!!!', '東京', '🙂', '123'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label, letterRange }) => [label, letterRange]),
        [
            ['0', null],
            ['1', null],
            ['2', null],
            ['3', null],
        ]
    )
})

test('maximizes letter assignments against exhaustive small boards', () => {
    const vocabulary = ['a', 'b', 'c', 'ab', 'ac', 'bc', 'abc']
    function maximum(words, position = 0, used = new Set()) {
        if (position === words.length) return 0
        let best = maximum(words, position + 1, used)
        for (const letter of words[position]) {
            if (used.has(letter)) continue
            best = Math.max(best, 1 + maximum(words, position + 1, new Set([...used, letter])))
        }
        return best
    }
    for (let board = 0; board < vocabulary.length ** 4; board++) {
        const words = Array.from(
            { length: 4 },
            (_, index) => vocabulary[Math.floor(board / vocabulary.length ** index) % vocabulary.length]
        )
        const shortcuts = createMatchCardShortcuts(cards(...words))
        const letters = Object.values(shortcuts).filter(({ letterRange }) => letterRange != null)
        assert.equal(letters.length, maximum(words), words.join(', '))
        assert.equal(new Set(letters.map(({ codes }) => codes.at(-1))).size, letters.length)
    }
})

test('initials ignore leading punctuation and Latin accents but preserve ё', () => {
    const shortcuts = createMatchCardShortcuts(cards(' “École”', 'ёлка', 'Ель', '東京'))
    assert.equal(find(shortcuts, 'e', 'KeyE'), 'card-0')
    assert.equal(find(shortcuts, 'é'), 'card-0')
    assert.equal(find(shortcuts, 'ё', 'Backquote'), 'card-1')
    assert.equal(find(shortcuts, 'е', 'KeyT'), 'card-2')
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['É', 'Ё', 'Е', '0']
    )
    assert.equal(shortcuts['card-3'].label, '0')
})

test('physical key takes priority, with character fallback when no code matches', () => {
    const shortcuts = createMatchCardShortcuts(cards('яблоко', 'pear'))
    assert.equal(find(shortcuts, 'z', 'KeyP'), 'card-1')
    assert.equal(find(shortcuts, 'Z'), 'card-0')
    assert.equal(find(shortcuts, 'Enter', 'Enter'), null)
    assert.equal(find({}, '0', 'Digit0'), null)
})
