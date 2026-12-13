<script lang="ts">
const paths = [
    'M12 2 A10 10 0 1 1 12 22 A10 10 0 1 1 12 2 Z',
    'M12 2 L15 8.5 22 9.5 17 14.5 18.2 21.5 12 18 5.8 21.5 7 14.5 2 9.5 9 8.5 Z',
    'M3 3 H21 V21 H3 Z',
    'M12 2 L22 20 H2 Z',
    'M8 2 H16 L22 8 V16 L16 22 H8 L2 16 V8 Z',
]
let nextShape = 0
</script>

<script setup lang="ts">
const zigzag = nextShape === paths.length
const path = zigzag ? 'M2 17 L7 7 12 17 17 7 22 17' : paths[nextShape]
nextShape = (nextShape + 1) % (paths.length + 1)
</script>

<template>
    <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
        class="text-primary"
    >
        <g :class="{ zigzag }">
            <path :d="path" opacity="0.2" />
            <path :d="path" pathLength="100" class="trail" />
        </g>
    </svg>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
    .trail {
        stroke-dasharray: 34 66;
        animation: trace 1.25s linear infinite;
    }

    .zigzag .trail {
        stroke-dasharray: 28 100;
        animation: shuttle 0.85s ease-in-out infinite alternate;
    }
}

@keyframes trace {
    to {
        stroke-dashoffset: -100;
    }
}

@keyframes shuttle {
    to {
        stroke-dashoffset: -72;
    }
}
</style>
