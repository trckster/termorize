<script lang="ts">
const paths = [
    null,
    'M12 2 L15 8.5 22 9.5 17 14.5 18.2 21.5 12 18 5.8 21.5 7 14.5 2 9.5 9 8.5 Z',
    'M3 3 H21 V21 H3 Z',
    'M12 2 L22 20 H2 Z',
    'M8 2 H16 L22 8 V16 L16 22 H8 L2 16 V8 Z',
    'M2 2 L15 3 4 12 20 10 9 21 22 22',
]
let nextShape = 0
</script>

<script setup lang="ts">
const path = paths[nextShape]
const zigzag = nextShape === paths.length - 1
nextShape = (nextShape + 1) % paths.length
</script>

<template>
    <div v-if="!path" aria-hidden="true" class="rounded-full border-b-2 border-primary motion-safe:animate-spin"></div>
    <svg
        v-else
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-linejoin="round"
        aria-hidden="true"
        class="text-primary"
    >
        <!-- Shorter, wider strokes taper the moving segment at both ends. -->
        <g class="trail" :class="{ zigzag }">
            <path :d="path" pathLength="100" stroke-width="0.5" stroke-dasharray="26 74" />
            <path :d="path" pathLength="100" stroke-width="1" stroke-dasharray="0 3 20 77" />
            <path :d="path" pathLength="100" stroke-width="1.5" stroke-dasharray="0 7 12 81" />
        </g>
    </svg>
</template>

<style scoped>
@media (prefers-reduced-motion: no-preference) {
    .trail {
        animation: trace 1s linear infinite;
    }

    .trail.zigzag {
        animation: shuttle 0.52s ease-in-out infinite alternate;
    }
}

@media (prefers-reduced-motion: reduce) {
    .trail path {
        stroke-dasharray: none;
    }
}

@keyframes trace {
    to {
        stroke-dashoffset: -100;
    }
}

@keyframes shuttle {
    to {
        stroke-dashoffset: -74;
    }
}
</style>
