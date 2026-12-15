<script setup lang="ts">
import LoadingShape from '@/components/LoadingShape.vue'
import { onMounted, onBeforeUnmount, ref } from 'vue'
import { ArrowDown } from '@lucide/vue'

const threshold = 50
const distance = ref(0)
const refreshing = ref(false)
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
        class="pull-refresh-active pointer-events-none fixed left-1/2 z-50 grid size-10 -translate-x-1/2 place-items-center rounded-full border bg-background shadow-md transition-opacity"
        :class="refreshing || distance >= threshold ? 'text-primary' : 'text-muted-foreground'"
        :style="{
            top: 'calc(env(safe-area-inset-top) + 10px)',
            opacity: refreshing ? 1 : Math.min(distance / threshold, 1),
            translate: '0 ' + (refreshing ? 0 : Math.min(distance - threshold, 0)) + 'px',
        }"
    >
        <LoadingShape v-if="refreshing" class="size-5" />
        <ArrowDown v-else class="size-5 transition-transform" :class="{ 'rotate-180': distance >= threshold }" />
    </div>
</template>

<style>
html:has(.pull-refresh-active) {
    overscroll-behavior-y: none;
}
</style>
