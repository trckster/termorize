<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'
import type { ExerciseMatchCard, MatchPairResult } from '@/api/exercises.ts'
import type { MatchCardShortcut } from '@/lib/matchShortcuts.ts'
import { Kbd } from '@/components/ui/kbd'

type MatchCardVisualState = 'idle' | 'selected' | 'green' | 'yellow' | 'red'
type MatchVocabularyState = {
    result: MatchPairResult | null
}
type MatchCardLayout = {
    x: number
    y: number
    width: number
    rotation: number
}
type PlacedCard = {
    x: number
    y: number
    width: number
    height: number
}
type PlacementCandidate = PlacedCard & {
    renderX: number
    renderY: number
}
type MatchConnectorTone = 'correct' | 'invalid'
type MatchConnectorCandidate = {
    key: string
    cardIds: [string, string]
    tone: MatchConnectorTone
}
type MatchConnector = MatchConnectorCandidate & {
    path: string
}
type Point = {
    x: number
    y: number
}
type CardGeometry = Point & {
    width: number
    height: number
}

const BOARD_INSET = 6
const CARD_GAP = 4
const CONNECTOR_CARD_GAP = 3
const ROTATION_PADDING = 4
const PLACEMENT_ATTEMPTS = 6000

const props = defineProps<{
    cards: ExerciseMatchCard[]
    cardShortcuts: Record<string, MatchCardShortcut>
    selectedCardIds: string[]
    vocabularyStates: Record<string, MatchVocabularyState>
    cardWrongAttempts: Record<string, number>
    disabled: boolean
    isSubmitting: boolean
    checkingText: string
    boardLabel: string
    correctText: string
    invalidText: string
}>()

const emit = defineEmits<{
    choose: [card: ExerciseMatchCard]
}>()

const boardRef = ref<HTMLElement | null>(null)
const boardSize = ref(0)
const boardWidth = ref(0)
const boardHeight = ref(0)
const fallbackCardWidth = ref(112)
const cardLayouts = ref<Record<string, MatchCardLayout>>({})
const cardGeometries = ref<Record<string, CardGeometry>>({})
const cardRefs = new Map<string, HTMLElement>()
const connectorStatus = ref('')
let resizeObserver: ResizeObserver | null = null

function clamp(value: number, min: number, max: number): number {
    return Math.min(max, Math.max(min, value))
}

function setCardRef(cardId: string, element: Element | ComponentPublicInstance | null) {
    if (element instanceof HTMLElement) {
        cardRefs.set(cardId, element)
    } else {
        cardRefs.delete(cardId)
    }
}

function getCardsByIds(cardIds: string[]): ExerciseMatchCard[] {
    return cardIds
        .map((cardId) => props.cards.find((card) => card.id === cardId))
        .filter((card): card is ExerciseMatchCard => card != null)
}

function getPair(cards: ExerciseMatchCard[]): [ExerciseMatchCard, ExerciseMatchCard] | null {
    const first = cards[0]
    const second = cards[1]
    return cards.length === 2 && first && second ? [first, second] : null
}

function isCorrectPair([first, second]: [ExerciseMatchCard, ExerciseMatchCard]): boolean {
    return first.vocabulary_id === second.vocabulary_id && first.side !== second.side
}

function getConnectorKey(cardIds: [string, string]): string {
    return `pair-${[...cardIds].sort().join('-')}`
}

function getConnectorEndpoints(start: CardGeometry, end: CardGeometry): [Point, Point] {
    const dx = end.x - start.x
    const dy = end.y - start.y
    const length = Math.hypot(dx, dy)
    if (length < 1) return [start, end]

    const directionX = dx / length
    const directionY = dy / length
    const getEdgeDistance = (geometry: CardGeometry) => {
        const horizontalDistance = Math.abs(directionX) > 0 ? geometry.width / 2 / Math.abs(directionX) : Infinity
        const verticalDistance = Math.abs(directionY) > 0 ? geometry.height / 2 / Math.abs(directionY) : Infinity
        return Math.min(horizontalDistance, verticalDistance) + CONNECTOR_CARD_GAP
    }
    const startDistance = getEdgeDistance(start)
    const endDistance = getEdgeDistance(end)

    return [
        {
            x: start.x + directionX * startDistance,
            y: start.y + directionY * startDistance,
        },
        {
            x: end.x - directionX * endDistance,
            y: end.y - directionY * endDistance,
        },
    ]
}

function buildWavyPath(start: Point, end: Point): string {
    const dx = end.x - start.x
    const dy = end.y - start.y
    const length = Math.hypot(dx, dy)
    if (length < 1) return `M ${start.x} ${start.y}`

    const perpendicularX = -dy / length
    const perpendicularY = dx / length
    const amplitude = clamp(length * 0.035, Math.min(3, length * 0.2), 11)
    const segmentCount = Math.max(2, Math.round(length / 34 / 2) * 2)
    let path = `M ${start.x.toFixed(1)} ${start.y.toFixed(1)}`

    for (let index = 0; index < segmentCount; index++) {
        const startProgress = index / segmentCount
        const endProgress = (index + 1) / segmentCount
        const controlProgress = (startProgress + endProgress) / 2
        const direction = index % 2 === 0 ? 1 : -1
        const controlX = start.x + dx * controlProgress + perpendicularX * amplitude * direction
        const controlY = start.y + dy * controlProgress + perpendicularY * amplitude * direction
        const endX = start.x + dx * endProgress
        const endY = start.y + dy * endProgress
        path += ` Q ${controlX.toFixed(1)} ${controlY.toFixed(1)} ${endX.toFixed(1)} ${endY.toFixed(1)}`
    }

    return path
}

function updateConnectorPositions() {
    const boardRect = boardRef.value?.getBoundingClientRect()
    if (!boardRect) return

    boardWidth.value = boardRect.width
    boardHeight.value = boardRect.height
    const nextGeometries: Record<string, CardGeometry> = {}

    for (const card of props.cards) {
        const cardElement = cardRefs.get(card.id)
        if (!cardElement) continue

        if (window.getComputedStyle(cardElement).position === 'absolute') {
            nextGeometries[card.id] = {
                x: cardElement.offsetLeft,
                y: cardElement.offsetTop,
                width: cardElement.offsetWidth,
                height: cardElement.offsetHeight,
            }
        } else {
            const cardRect = cardElement.getBoundingClientRect()
            nextGeometries[card.id] = {
                x: cardRect.left - boardRect.left + cardRect.width / 2,
                y: cardRect.top - boardRect.top + cardRect.height / 2,
                width: cardRect.width,
                height: cardRect.height,
            }
        }
    }

    cardGeometries.value = nextGeometries
}

function createSeededRandom(seedInput: string): () => number {
    let seed = 2166136261
    for (let index = 0; index < seedInput.length; index++) {
        seed ^= seedInput.charCodeAt(index)
        seed = Math.imul(seed, 16777619)
    }

    return () => {
        seed += 0x6d2b79f5
        let value = seed
        value = Math.imul(value ^ (value >>> 15), value | 1)
        value ^= value + Math.imul(value ^ (value >>> 7), value | 61)
        return ((value ^ (value >>> 14)) >>> 0) / 4294967296
    }
}

function getLongestWordLength(text: string): number {
    return Math.max(
        ...text
            .trim()
            .split(/\s+/u)
            .filter(Boolean)
            .map((word) => word.length),
        0
    )
}

function estimateCardWidth(card: ExerciseMatchCard, baseWidth: number, maxWidth: number): number {
    const horizontalPadding = 28
    const averageCharacterWidth = 9.5
    const longestWordWidth = Math.ceil(getLongestWordLength(card.word) * averageCharacterWidth + horizontalPadding)
    return Math.round(clamp(Math.max(baseWidth, longestWordWidth), baseWidth, maxWidth))
}

function estimateCardHeight(card: ExerciseMatchCard, width: number): number {
    const contentWidth = Math.max(1, width - 24)
    const averageCharacterWidth = 8
    const charactersPerLine = clamp(Math.floor(contentWidth / averageCharacterWidth), 6, 18)
    const lines = clamp(Math.ceil(card.word.length / charactersPerLine), 1, 5)
    const shortcutHeight = props.cardShortcuts[card.id]?.letterRange == null ? 12 : 0
    return Math.max(64, 34 + lines * 19 + shortcutHeight)
}

function getMatchCardWordParts(card: ExerciseMatchCard) {
    const range = props.cardShortcuts[card.id]?.letterRange
    if (!range) return [{ text: card.word, isShortcut: false }]
    return [
        { text: card.word.slice(0, range.start), isShortcut: false },
        { text: card.word.slice(range.start, range.end), isShortcut: true },
        { text: card.word.slice(range.end), isShortcut: false },
    ].filter((part) => part.text.length > 0)
}

function isInsideCircle(x: number, y: number, width: number, height: number, size: number): boolean {
    const radius = size / 2 - BOARD_INSET
    const corners: Array<[number, number]> = [
        [x - width / 2, y - height / 2],
        [x + width / 2, y - height / 2],
        [x - width / 2, y + height / 2],
        [x + width / 2, y + height / 2],
    ]

    return corners.every(([cornerX, cornerY]) => {
        const dx = cornerX - size / 2
        const dy = cornerY - size / 2
        return dx * dx + dy * dy <= radius * radius
    })
}

function overlapsPlacedCards(candidate: PlacedCard, placed: PlacedCard[]): boolean {
    return placed.some((item) => {
        const horizontalClearance = (candidate.width + item.width) / 2 + CARD_GAP
        const verticalClearance = (candidate.height + item.height) / 2 + CARD_GAP
        return (
            Math.abs(candidate.x - item.x) < horizontalClearance && Math.abs(candidate.y - item.y) < verticalClearance
        )
    })
}

function getCircleOverflow(candidate: PlacedCard, size: number): number {
    const radius = size / 2 - BOARD_INSET
    const maxDistanceSquared = radius * radius
    const corners: Array<[number, number]> = [
        [candidate.x - candidate.width / 2, candidate.y - candidate.height / 2],
        [candidate.x + candidate.width / 2, candidate.y - candidate.height / 2],
        [candidate.x - candidate.width / 2, candidate.y + candidate.height / 2],
        [candidate.x + candidate.width / 2, candidate.y + candidate.height / 2],
    ]

    return corners.reduce((overflow, [cornerX, cornerY]) => {
        const dx = cornerX - size / 2
        const dy = cornerY - size / 2
        return overflow + Math.max(0, dx * dx + dy * dy - maxDistanceSquared)
    }, 0)
}

function getOverlapPenalty(candidate: PlacedCard, placed: PlacedCard[]): number {
    return placed.reduce((penalty, item) => {
        const overlapX = (candidate.width + item.width) / 2 + CARD_GAP - Math.abs(candidate.x - item.x)
        const overlapY = (candidate.height + item.height) / 2 + CARD_GAP - Math.abs(candidate.y - item.y)
        if (overlapX <= 0 || overlapY <= 0) return penalty
        return penalty + overlapX * overlapY
    }, 0)
}

function getPlacementScore(candidate: PlacedCard, placed: PlacedCard[], size: number): number {
    return getOverlapPenalty(candidate, placed) + getCircleOverflow(candidate, size) * 10
}

function fallbackPosition(
    index: number,
    total: number,
    size: number,
    width: number,
    height: number
): { x: number; y: number } {
    const radius = size / 2
    const diagonal = Math.sqrt(width * width + height * height) / 2
    const maxRadius = Math.max(0, radius - diagonal - 8)
    const ringRadius = maxRadius * (index % 3 === 0 ? 0.42 : index % 3 === 1 ? 0.72 : 0.92)
    const angle = -Math.PI / 2 + (index / total) * Math.PI * 2

    return {
        x: radius + Math.cos(angle) * ringRadius,
        y: radius + Math.sin(angle) * ringRadius,
    }
}

function generateMatchCardLayouts() {
    const size = boardSize.value
    if (size <= 0 || props.cards.length === 0) {
        cardLayouts.value = {}
        return
    }

    const baseWidth = Math.round(clamp(size * 0.2, 60, 112))
    const maxWidth = Math.round(clamp(size * 0.44, baseWidth, 240))
    fallbackCardWidth.value = baseWidth

    const random = createSeededRandom(props.cards.map((card) => card.id).join('|'))
    const layouts: Record<string, MatchCardLayout> = {}
    const placed: PlacedCard[] = []

    props.cards.forEach((card, index) => {
        const width = estimateCardWidth(card, baseWidth, maxWidth)
        const height = estimateCardHeight(card, width)
        const placementWidth = width + ROTATION_PADDING
        const placementHeight = height + ROTATION_PADDING
        const radius = size / 2
        const diagonal = Math.sqrt(placementWidth * placementWidth + placementHeight * placementHeight) / 2
        const maxRadius = Math.max(0, radius - diagonal - 8)
        const fallback = fallbackPosition(index, props.cards.length, size, placementWidth, placementHeight)
        let selected: PlacementCandidate = {
            x: fallback.x,
            y: fallback.y,
            renderX: fallback.x,
            renderY: fallback.y,
            width: placementWidth,
            height: placementHeight,
        }
        let selectedScore = getPlacementScore(selected, placed, size)

        const considerCandidate = (x: number, y: number): boolean => {
            const candidate = {
                x,
                y,
                renderX: x,
                renderY: y,
                width: placementWidth,
                height: placementHeight,
            }
            const score = getPlacementScore(candidate, placed, size)

            if (score < selectedScore) {
                selected = candidate
                selectedScore = score
            }

            if (
                isInsideCircle(candidate.x, candidate.y, candidate.width, candidate.height, size) &&
                !overlapsPlacedCards(candidate, placed)
            ) {
                selected = candidate
                selectedScore = 0
                return true
            }

            return false
        }

        for (let attempt = 0; attempt < PLACEMENT_ATTEMPTS; attempt++) {
            const angle = random() * Math.PI * 2
            const distance = Math.sqrt(random()) * maxRadius
            if (considerCandidate(radius + Math.cos(angle) * distance, radius + Math.sin(angle) * distance)) {
                break
            }
        }

        if (selectedScore > 0) {
            const ringCount = 6
            const stepsPerRing = Math.max(18, props.cards.length * 5)
            const angleOffset = index * 2.399963229728653

            for (let ring = 0; ring < ringCount && selectedScore > 0; ring++) {
                const distance = maxRadius * ((ring + 1) / ringCount)

                for (let step = 0; step < stepsPerRing; step++) {
                    const angle = angleOffset + (step / stepsPerRing) * Math.PI * 2
                    if (considerCandidate(radius + Math.cos(angle) * distance, radius + Math.sin(angle) * distance)) {
                        break
                    }
                }
            }
        }

        placed.push({ x: selected.x, y: selected.y, width: placementWidth, height: placementHeight })
        layouts[card.id] = {
            x: Math.round(selected.renderX),
            y: Math.round(selected.renderY),
            width,
            rotation: Math.round((random() * 10 - 5) * 10) / 10,
        }
    })

    cardLayouts.value = layouts
}

function updateBoardSize() {
    const rect = boardRef.value?.getBoundingClientRect()
    const size = rect ? Math.min(rect.width, rect.height) : 0
    if (size > 0 && Math.abs(size - boardSize.value) > 1) {
        boardSize.value = size
        generateMatchCardLayouts()
    }
}

const connectorCandidates = computed<MatchConnectorCandidate[]>(() => {
    const candidates: MatchConnectorCandidate[] = []

    for (const [vocabularyId, state] of Object.entries(props.vocabularyStates)) {
        if (state.result == null) continue

        const pair = props.cards.filter((card) => card.vocabulary_id === vocabularyId)
        const original = pair.find((card) => card.side === 'original')
        const translation = pair.find((card) => card.side === 'translation')
        if (!original || !translation) continue

        const cardIds: [string, string] = [original.id, translation.id]
        candidates.push({
            key: getConnectorKey(cardIds),
            cardIds,
            tone: state.result === 'wrong' ? 'invalid' : 'correct',
        })
    }

    return candidates
})

const connectors = computed<MatchConnector[]>(() =>
    connectorCandidates.value.flatMap((connector) => {
        const startGeometry = cardGeometries.value[connector.cardIds[0]]
        const endGeometry = cardGeometries.value[connector.cardIds[1]]
        if (!startGeometry || !endGeometry) return []
        const [start, end] = getConnectorEndpoints(startGeometry, endGeometry)
        if (!start || !end) return []
        return [{ ...connector, path: buildWavyPath(start, end) }]
    })
)

const connectorViewBox = computed(() => `0 0 ${boardWidth.value || 1} ${boardHeight.value || 1}`)

function getMatchCardVisualState(card: ExerciseMatchCard): MatchCardVisualState {
    const state = props.vocabularyStates[card.vocabulary_id]
    if (!state) return 'idle'
    if (state.result === 'wrong') return 'red'
    if (state.result === 'correct' || state.result === 'almost') return 'green'
    if (props.selectedCardIds.includes(card.id)) return 'selected'
    if ((props.cardWrongAttempts[card.id] ?? 0) > 0) return 'yellow'
    return 'idle'
}

function getMatchCardClass(card: ExerciseMatchCard): string {
    const visualState = getMatchCardVisualState(card)
    if (visualState === 'green') return 'quiz-match-card--green'
    if (visualState === 'yellow') return 'quiz-match-card--yellow'
    if (visualState === 'red') return 'quiz-match-card--red'
    if (visualState === 'selected') return 'quiz-match-card--selected'
    return 'quiz-match-card--idle'
}

function isMatchCardResolved(card: ExerciseMatchCard): boolean {
    const result = props.vocabularyStates[card.vocabulary_id]?.result
    return result === 'correct' || result === 'almost' || result === 'wrong'
}

watch(
    () => props.cards.map((card) => card.id).join('|'),
    async () => {
        await nextTick()
        updateBoardSize()
        updateConnectorPositions()
    }
)

watch(
    () => props.selectedCardIds.join('|'),
    (selectedIds) => {
        const selectedPair = getPair(getCardsByIds(selectedIds ? selectedIds.split('|') : []))
        if (selectedPair) {
            const isCorrect = isCorrectPair(selectedPair)
            connectorStatus.value = `${selectedPair[0].word}, ${selectedPair[1].word}: ${
                isCorrect ? props.correctText : props.invalidText
            }`
        } else if (props.selectedCardIds.length === 1) {
            connectorStatus.value = ''
        }
    }
)

watch(
    [() => JSON.stringify(props.vocabularyStates), cardLayouts],
    async () => {
        await nextTick()
        updateConnectorPositions()
    },
    { flush: 'post' }
)

onMounted(async () => {
    await nextTick()
    updateBoardSize()
    updateConnectorPositions()

    if (boardRef.value && typeof ResizeObserver !== 'undefined') {
        resizeObserver = new ResizeObserver(async () => {
            updateBoardSize()
            await nextTick()
            updateConnectorPositions()
        })
        resizeObserver.observe(boardRef.value)
    }
})

onBeforeUnmount(() => {
    resizeObserver?.disconnect()
})
</script>

<template>
    <div
        ref="boardRef"
        class="quiz-match-board relative mx-auto aspect-square w-full max-w-[680px]"
        role="group"
        :aria-label="boardLabel"
    >
        <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{{ connectorStatus }}</p>

        <svg
            class="quiz-match-connectors pointer-events-none absolute inset-0 z-0 h-full w-full overflow-visible"
            :viewBox="connectorViewBox"
            preserveAspectRatio="none"
            aria-hidden="true"
            focusable="false"
        >
            <g v-for="connector in connectors" :key="connector.key">
                <path
                    :d="connector.path"
                    pathLength="1"
                    class="quiz-match-connector quiz-match-connector--underlay"
                    :class="`quiz-match-connector--${connector.tone}`"
                />
                <path
                    :d="connector.path"
                    pathLength="1"
                    class="quiz-match-connector"
                    :class="`quiz-match-connector--${connector.tone}`"
                />
            </g>
        </svg>

        <button
            v-for="card in cards"
            :key="card.id"
            :ref="(element) => setCardRef(card.id, element)"
            type="button"
            :disabled="disabled || isMatchCardResolved(card)"
            :aria-pressed="selectedCardIds.includes(card.id)"
            :aria-keyshortcuts="cardShortcuts[card.id]?.keys.join(' ')"
            :title="cardShortcuts[card.id] ? `${card.word} (${cardShortcuts[card.id].label})` : card.word"
            :class="[
                getMatchCardClass(card),
                { 'quiz-match-card--digit-shortcut': cardShortcuts[card.id]?.letterRange == null },
            ]"
            :style="{
                left: `${cardLayouts[card.id]?.x ?? boardSize / 2}px`,
                top: `${cardLayouts[card.id]?.y ?? boardSize / 2}px`,
                width: `${cardLayouts[card.id]?.width ?? fallbackCardWidth}px`,
                transform: `translate(-50%, -50%) rotate(${cardLayouts[card.id]?.rotation ?? 0}deg)`,
            }"
            class="quiz-match-card absolute z-10 flex min-h-14 items-center justify-center rounded-md border px-3 py-2 text-center text-sm font-semibold leading-tight shadow-sm transition-[background-color,border-color,box-shadow,filter,transform] duration-200 ease-out focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-default sm:min-h-16 sm:px-3.5 sm:py-2.5"
            @click="emit('choose', card)"
        >
            <Kbd
                v-if="cardShortcuts[card.id] && cardShortcuts[card.id].letterRange == null"
                class="absolute right-1.5 top-1.5 h-3 min-w-0 bg-transparent p-0 text-[10px] font-normal leading-none"
                aria-hidden="true"
                >{{ cardShortcuts[card.id].label }}</Kbd
            >
            <span class="quiz-match-card__text w-full min-w-0">
                <span
                    v-for="(part, index) in getMatchCardWordParts(card)"
                    :key="index"
                    :class="{ 'quiz-match-card__shortcut-letter': part.isShortcut }"
                    >{{ part.text }}</span
                >
            </span>
        </button>

        <div
            v-if="isSubmitting"
            class="absolute inset-x-0 bottom-8 z-20 mx-auto flex w-fit items-center gap-2 rounded-md border border-border bg-background px-3 py-2 text-sm text-muted-foreground shadow-sm"
        >
            <span
                class="quiz-inline-spinner h-4 w-4 rounded-full border-2 border-muted-foreground/35 border-t-muted-foreground"
                aria-hidden="true"
            ></span>
            {{ checkingText }}
        </div>
    </div>
</template>

<style scoped>
.quiz-match-connector {
    fill: none;
    stroke: oklch(0.98 0.006 155);
    stroke-width: 3.25;
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-dasharray: 1;
    vector-effect: non-scaling-stroke;
    animation: quiz-match-connector-draw 180ms cubic-bezier(0.16, 1, 0.3, 1) both;
}

.quiz-match-connector--invalid {
    stroke: oklch(0.79 0.12 24);
    stroke-dasharray: 3 4;
    stroke-linecap: butt;
    animation-name: quiz-match-connector-invalid-in;
}

.quiz-match-connector--underlay {
    stroke: hsl(var(--overlay) / 0.2);
    stroke-width: 6.5;
    stroke-dasharray: 1;
    stroke-linecap: round;
    animation-name: quiz-match-connector-draw;
}

.quiz-match-card {
    color: hsl(var(--foreground));
    background: hsl(var(--background));
    border-color: hsl(var(--border));
}

.quiz-match-card__text {
    overflow-wrap: anywhere;
    word-break: normal;
}

.quiz-match-card__shortcut-letter {
    text-decoration: underline;
    text-decoration-thickness: 1px;
    text-underline-offset: 0.2em;
}

.quiz-match-card.quiz-match-card--digit-shortcut {
    padding-top: 1.25rem;
}

.quiz-match-card--idle:hover:not(:disabled) {
    border-color: color-mix(in oklab, hsl(var(--primary)) 42%, hsl(var(--border)));
    box-shadow: 0 14px 28px -24px hsl(var(--primary));
    filter: brightness(1.02);
}

.quiz-match-card--selected {
    border-color: color-mix(in oklab, hsl(var(--primary)) 65%, hsl(var(--border)));
    background: color-mix(in oklab, hsl(var(--primary)) 12%, hsl(var(--background)));
    box-shadow:
        0 0 0 2px color-mix(in oklab, hsl(var(--primary)) 18%, transparent),
        0 16px 28px -24px hsl(var(--primary));
}

.quiz-match-card--green {
    border-color: color-mix(in oklab, hsl(var(--success)) 55%, hsl(var(--border)));
    background: color-mix(in oklab, hsl(var(--success)) 14%, hsl(var(--background)));
    color: color-mix(in oklab, hsl(var(--success)) 76%, hsl(var(--foreground)));
}

.quiz-match-card--yellow {
    border-color: color-mix(in oklab, hsl(var(--warning)) 60%, hsl(var(--border)));
    background: color-mix(in oklab, hsl(var(--warning)) 16%, hsl(var(--background)));
    color: color-mix(in oklab, hsl(var(--warning)) 76%, hsl(var(--foreground)));
}

.quiz-match-card--red {
    border-color: color-mix(in oklab, hsl(var(--destructive)) 58%, hsl(var(--border)));
    background: color-mix(in oklab, hsl(var(--destructive)) 14%, hsl(var(--background)));
    color: color-mix(in oklab, hsl(var(--destructive)) 78%, hsl(var(--foreground)));
}

.quiz-inline-spinner {
    animation: quiz-spin 0.7s linear infinite;
}

@keyframes quiz-spin {
    to {
        transform: rotate(360deg);
    }
}

@keyframes quiz-match-connector-draw {
    from {
        stroke-dashoffset: 1;
    }

    to {
        stroke-dashoffset: 0;
    }
}

@keyframes quiz-match-connector-invalid-in {
    from {
        opacity: 0;
        stroke-dashoffset: 5;
    }

    to {
        opacity: 1;
        stroke-dashoffset: 0;
    }
}

@media (max-width: 639px) {
    .quiz-match-board {
        display: grid;
        aspect-ratio: auto;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        column-gap: 1.25rem;
        row-gap: 1.25rem;
        max-width: none;
    }

    .quiz-match-card {
        position: relative !important;
        left: auto !important;
        top: auto !important;
        width: 100% !important;
        min-height: 4rem;
        padding: 0.625rem 0.5rem;
        transform: none !important;
    }

    .quiz-match-board > div {
        position: static;
        grid-column: 1 / -1;
        margin-top: 0.5rem;
    }
}

@media (prefers-reduced-motion: reduce) {
    .quiz-match-connector {
        animation: none;
    }

    .quiz-match-card {
        transition: none;
    }

    .quiz-inline-spinner {
        animation: none;
    }
}
</style>
