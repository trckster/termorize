<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, Check, Flame, Minus } from '@lucide/vue'
import type { ExerciseStatistics } from '@/api/exercises'
import { useI18n } from '@/composables/useI18n'

const props = defineProps<{
    streak: ExerciseStatistics['streak']
    activity: ExerciseStatistics['exercise_activity']
}>()

const { t, locale } = useI18n()
const solved = computed(() => (props.activity.at(-1)?.completed ?? 0) > 0)
const days = computed(() => {
    const weekday = new Intl.DateTimeFormat(locale.value, { weekday: 'short', timeZone: 'UTC' })
    const date = new Intl.DateTimeFormat(locale.value, { dateStyle: 'long', timeZone: 'UTC' })
    return props.activity.slice(-7).map(({ date: key, completed }) => ({
        key,
        completed,
        weekday: weekday.format(new Date(key)),
        label: date.format(new Date(key)),
    }))
})

function duration(count: number) {
    const form = new Intl.PluralRules(locale.value).select(count)
    const words = t.value.streakDays
    return `${count} ${form === 'one' ? words.one : form === 'few' ? words.few : words.other}`
}
</script>

<template>
    <section
        :aria-label="t.streakTitle"
        class="flex flex-col gap-5 rounded-xl border border-border bg-card p-5 md:flex-row md:items-center md:justify-between md:gap-8 md:p-6"
    >
        <div>
            <h2 class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <Flame class="size-5 text-primary" aria-hidden="true" />
                <span class="font-medium">{{ t.streakTitle }}</span>
                <span class="text-xl font-semibold tabular-nums">{{ duration(streak.current) }}</span>
                <span class="ml-1 text-sm text-muted-foreground">{{ t.streakBest }} · {{ duration(streak.best) }}</span>
            </h2>
            <p class="mt-1.5 text-sm leading-6 text-muted-foreground">
                {{ solved ? t.streakDone : streak.current ? t.streakContinue : t.streakStart }}
            </p>
            <RouterLink
                v-if="!solved"
                to="/quiz?from=statistics"
                class="mt-1 inline-flex min-h-11 items-center gap-1.5 rounded-sm text-sm font-medium text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
                {{ t.quizStart }} <ArrowRight class="size-4 text-primary" aria-hidden="true" />
            </RouterLink>
        </div>
        <ol class="grid shrink-0 grid-cols-7 gap-1 md:w-80 lg:w-96">
            <li v-for="(day, i) in days" :key="day.key" class="flex flex-col items-center gap-2">
                <time
                    :datetime="day.key"
                    :aria-current="i === days.length - 1 ? 'date' : undefined"
                    class="text-xs"
                    :class="i === days.length - 1 ? 'font-semibold' : 'text-muted-foreground'"
                >
                    <span class="capitalize" aria-hidden="true">{{ day.weekday }}</span>
                    <span class="sr-only"
                        >{{ day.label }} — {{ day.completed ? t.streakSolved : t.streakUnsolved }}</span
                    >
                </time>
                <span
                    aria-hidden="true"
                    class="grid size-7 place-items-center rounded-full sm:size-8"
                    :class="[
                        day.completed ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground',
                        i === days.length - 1 && 'ring-2 ring-primary ring-offset-2 ring-offset-card',
                    ]"
                >
                    <Check v-if="day.completed" class="size-4" />
                    <Minus v-else-if="i !== days.length - 1" class="size-3" />
                </span>
            </li>
        </ol>
    </section>
</template>
