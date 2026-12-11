import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createMatchCardShortcuts, getMatchCardIdForShortcut } from './matchShortcuts.ts'

const cards = (...words) => words.map((word, index) => ({ id: `card-${index}`, word }))
const find = (shortcuts, key, code = '') => getMatchCardIdForShortcut({ key, code }, shortcuts)

test('all ten cards keep a digit, including zero and numeric keypad keys', () => {
    const shortcuts = createMatchCardShortcuts(cards(...Array(10).fill('apple')))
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
    assert.equal(shortcuts['card-0'].label, '0 · Я/Z')
    assert.equal(find(shortcuts, 'z', 'KeyZ'), 'card-0')
    assert.equal(find(shortcuts, 'я', 'KeyZ'), 'card-0')
    assert.equal(find(shortcuts, 'з', 'KeyP'), 'card-1')
})

test('duplicate initials and collisions across layouts use digits only', () => {
    const shortcuts = createMatchCardShortcuts(cards('apple', 'apricot', 'яблоко', 'zebra'))
    assert.deepEqual(
        Object.values(shortcuts).map(({ label }) => label),
        ['0', '1', '2', '3']
    )
    for (const key of ['a', 'ф', 'я', 'z']) assert.equal(find(shortcuts, key), null)
})

test('initials ignore leading punctuation and Latin accents but preserve ё', () => {
    const shortcuts = createMatchCardShortcuts(cards(' “École”', 'ёлка', 'Ель', '東京'))
    assert.equal(find(shortcuts, 'e', 'KeyE'), 'card-0')
    assert.equal(find(shortcuts, 'é'), 'card-0')
    assert.equal(find(shortcuts, 'ё', 'Backquote'), 'card-1')
    assert.equal(find(shortcuts, 'е', 'KeyT'), 'card-2')
    assert.equal(shortcuts['card-3'].label, '3')
})

test('physical key takes priority, with character fallback when no code matches', () => {
    const shortcuts = createMatchCardShortcuts(cards('яблоко', 'pear'))
    assert.equal(find(shortcuts, 'z', 'KeyP'), 'card-1')
    assert.equal(find(shortcuts, 'Z'), 'card-0')
    assert.equal(find(shortcuts, 'Enter', 'Enter'), null)
    assert.equal(find({}, '0', 'Digit0'), null)
})
