<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import LoadingShape from '@/components/LoadingShape.vue'
import { ArrowDown } from '@lucide/vue'

const threshold = 50
const distance = ref(0)
const refreshing = ref(false)
const dragging = computed(() => distance.value > 0)
const offset = computed(() => {
    if (refreshing.value) return threshold
    if (distance.value <= threshold) return distance.value
    // Add resistance after the release cue, limiting the gap to 90px.
    return threshold + 40 * (1 - Math.exp((threshold - distance.value) / 60))
})
defineExpose({ dragging, offset })

let start: Touch | undefined
let timer: number | undefined

function cancel() {
    start = undefined
    distance.value = 0
}

function begin(event: TouchEvent) {
    cancel()
    if (refreshing.value || event.touches.length !== 1 || window.scrollY > 0 || event.defaultPrevented) return
    if (window.visualViewport && window.visualViewport.scale > 1) return
    if (!(event.target instanceof Element) || !event.target.closest('#app')) return
    if (event.target.closest('[role="dialog"],[draggable="true"],.collection-drag-handle')) return

    // Let the touched panel scroll back to the top before accepting a new pull.
    for (let el: Element | null = event.target; el && el !== document.body; el = el.parentElement) {
        if (el.scrollTop > 0 && /auto|scroll/.test(getComputedStyle(el).overflowY)) return
    }
    start = event.touches[0]
}

function move(event: TouchEvent) {
    if (!start || event.touches.length !== 1 || !event.cancelable || event.defaultPrevented || window.scrollY > 0)
        return cancel()
    const touch = event.touches[0]
    const dy = touch.clientY - start.clientY
    if (dy <= 0 || Math.abs(touch.clientX - start.clientX) >= dy) return cancel()
    event.preventDefault()
    distance.value = dy
}

function end(event: TouchEvent) {
    const touch = event.changedTouches[0]
    const ready = start && distance.value >= threshold && touch.clientY - start.clientY >= threshold
    cancel()
    if (!ready || window.scrollY > 0) return
    refreshing.value = true
    timer = window.setTimeout(() => window.location.reload(), 200)
}

onMounted(() => {
    document.addEventListener('touchstart', begin, { passive: true })
    // The browser decides whether scrolling can be cancelled when the gesture starts.
    document.addEventListener('touchmove', move, { passive: false })
    document.addEventListener('touchend', end)
    document.addEventListener('touchcancel', cancel)
})

onBeforeUnmount(() => {
    cancel()
    window.clearTimeout(timer)
    document.removeEventListener('touchstart', begin)
    document.removeEventListener('touchmove', move)
    document.removeEventListener('touchend', end)
    document.removeEventListener('touchcancel', cancel)
})
</script>

<template>
    <div
        aria-hidden="true"
        class="pull-refresh-active pointer-events-none fixed inset-x-0 z-50 grid place-items-center overflow-hidden bg-secondary"
        :class="refreshing || distance >= threshold ? 'text-primary' : 'text-muted-foreground'"
        :style="{ opacity: refreshing ? 1 : Math.min(distance / threshold, 1) }"
    >
        <LoadingShape v-if="refreshing" class="size-6" />
        <ArrowDown
            v-else
            class="size-6 motion-safe:transition-transform"
            :class="{ 'rotate-180': distance >= threshold }"
        />
    </div>
</template>

<style>
html:has(.pull-refresh-active) {
    overscroll-behavior-y: none;
}

/* A transform on the shell would anchor fixed controls to the full document. */
.pull-screen {
    position: relative;
    top: var(--pull-offset, 0px);
}

.pull-screen .fixed:not(.pull-refresh-active) {
    translate: 0 var(--pull-offset, 0px);
}

.pull-refresh-active {
    top: env(safe-area-inset-top);
    height: var(--pull-offset, 0px);
}

@media (prefers-reduced-motion: no-preference) {
    .pull-screen:not(.pull-dragging) {
        transition: top 240ms ease-out;
    }

    .pull-screen:not(.pull-dragging) .fixed:not(.pull-refresh-active) {
        transition: translate 240ms ease-out;
    }

    .pull-screen:not(.pull-dragging) .pull-refresh-active {
        transition:
            height 240ms ease-out,
            opacity 240ms ease-out;
    }
}
</style>
