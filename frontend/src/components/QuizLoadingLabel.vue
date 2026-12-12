<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from '@/composables/useI18n'

const { t } = useI18n()
const messages = [
    { lang: 'en', text: 'Loading question…' },
    { lang: 'ru', text: 'Загрузка вопроса…' },
    { lang: 'it', text: 'Caricamento della domanda…' },
    { lang: 'es', text: 'Cargando la pregunta…' },
    { lang: 'fr', text: 'Chargement de la question…' },
    { lang: 'de', text: 'Frage wird geladen…' },
    { lang: 'ja', text: '問題を読み込んでいます…' },
    { lang: 'pt', text: 'Carregando a pergunta…' },
]

const message = ref(messages[0]!)
const label = ref<HTMLElement>()
const reels = ref<{ from: string; to: string; delay: string; faces: string[] }[]>([])
let timer: number
let finish: number

function changeLanguage() {
    const choices = messages.filter(({ lang }) => lang !== message.value.lang)
    const previous = Array.from(message.value.text)
    message.value = choices[Math.floor(Math.random() * choices.length)]!
    if (!label.value || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

    const context = document.createElement('canvas').getContext('2d')
    if (!context) return
    const style = getComputedStyle(label.value)
    context.font = `${style.fontSize} ${style.fontFamily}`
    const width = (letter: string) => `${context.measureText(letter).width}px`
    const next = Array.from(message.value.text)
    const letters = next.filter((letter) => letter !== ' ' && letter !== '…')
    const randomLetter = () => letters[Math.floor(Math.random() * letters.length)]!
    const count = Math.max(previous.length, next.length)
    reels.value = Array.from({ length: count }, (_, index) => {
        const from = previous[index] ?? ''
        const to = next[index] ?? ''
        return {
            from: width(from),
            to: width(to),
            delay: `${(320 * index) / count}ms`,
            faces: [from, randomLetter(), randomLetter(), randomLetter(), to],
        }
    })
    finish = window.setTimeout(() => (reels.value = []), 800)
}

onMounted(() => {
    timer = window.setInterval(changeLanguage, 2000)
})
onUnmounted(() => {
    window.clearInterval(timer)
    window.clearTimeout(finish)
})
</script>

<template>
    <p class="text-center text-sm text-muted-foreground">
        <span class="sr-only" role="status">{{ t.quizLoading }}</span>
        <span ref="label" aria-hidden="true" :lang="message.lang" class="flex h-5 justify-center">
            <template v-if="reels.length">
                <span
                    v-for="(reel, index) in reels"
                    :key="index"
                    class="reel"
                    :style="{ '--from': reel.from, '--to': reel.to, '--delay': reel.delay }"
                >
                    <span v-for="(face, i) in reel.faces" :key="i" :style="{ '--step': i }">{{ face }}</span>
                </span>
            </template>
            <template v-else>{{ message.text }}</template>
        </span>
    </p>
</template>

<style scoped>
.reel {
    position: relative;
    perspective: 90px;
    animation: resize 440ms ease-in-out var(--delay) both;
}

.reel > span {
    position: absolute;
    inset: 0;
    animation: rotate 220ms linear calc(var(--delay) + (var(--step) - 1) * 110ms) both;
}

.reel > span:first-child {
    animation: depart 110ms linear var(--delay) both;
}

.reel > span:last-child {
    animation: arrive 110ms ease-out calc(var(--delay) + 330ms) both;
}

@keyframes resize {
    from {
        width: var(--from);
    }
    to {
        width: var(--to);
    }
}

@keyframes rotate {
    from {
        opacity: 0;
        transform: rotateX(-90deg) translateZ(10px);
    }
    50% {
        opacity: 1;
        transform: rotateX(0) translateZ(10px);
    }
    to {
        opacity: 0;
        transform: rotateX(90deg) translateZ(10px);
    }
}

@keyframes depart {
    to {
        opacity: 0;
        transform: rotateX(90deg) translateZ(10px);
    }
}

@keyframes arrive {
    from {
        opacity: 0;
        transform: rotateX(-90deg) translateZ(10px);
    }
}
</style>
