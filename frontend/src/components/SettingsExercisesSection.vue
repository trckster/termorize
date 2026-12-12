<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Send, Monitor } from '@lucide/vue'
import type { UserSettings } from '@/api/auth'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useI18n } from '@/composables/useI18n'
import { exerciseGroups, type ExerciseType } from '@/lib/exerciseTypes'

const props = defineProps<{ settings?: UserSettings }>()
const { t } = useI18n()
const sections = [
    { key: 'telegram_exercise_types', title: 'settingsExerciseBot', icon: Send },
    { key: 'quiz_exercise_types', title: 'settingsExerciseQuiz', icon: Monitor },
] as const

type Group = (typeof exerciseGroups)[number]['label']

function selectedGroups(types?: ExerciseType[]): Group[] {
    return exerciseGroups
        .filter((group) => !types || group.types.some((type) => types.includes(type)))
        .map((group) => group.label)
}

function selections() {
    return {
        telegram_exercise_types: selectedGroups(props.settings?.telegram_exercise_types),
        quiz_exercise_types: selectedGroups(props.settings?.quiz_exercise_types),
    }
}

function selectedTypes(groups: Group[]): ExerciseType[] {
    return exerciseGroups.filter((group) => groups.includes(group.label)).flatMap((group) => [...group.types])
}

const selected = ref(selections())
watch(
    () => props.settings,
    () => {
        selected.value = selections()
    }
)

const changes = computed(() => {
    const saved = selections()
    const changed = sections.some(({ key }) =>
        exerciseGroups.some(({ label }) => selected.value[key].includes(label) !== saved[key].includes(label))
    )
    if (!changed) return null
    return {
        telegram_exercise_types: selectedTypes(selected.value.telegram_exercise_types),
        quiz_exercise_types: selectedTypes(selected.value.quiz_exercise_types),
    }
})

function isLast(types: Group[], type: Group) {
    return types.length === 1 && types[0] === type
}

defineExpose({ changes })
</script>

<template>
    <Card id="exercise-preferences">
        <CardHeader>
            <CardTitle>{{ t.settingsExerciseTypes }}</CardTitle>
            <CardDescription>{{ t.settingsExerciseHint }}</CardDescription>
        </CardHeader>
        <CardContent>
            <div class="grid gap-6 md:grid-cols-2 md:gap-10">
                <fieldset v-for="{ key, title, icon } in sections" :key="key" class="min-w-0">
                    <legend class="mb-2 w-full border-b pb-3">
                        <span class="flex items-center gap-2 font-semibold">
                            <component :is="icon" class="size-4 text-primary" aria-hidden="true" />
                            {{ t[title] }}
                            <span class="ml-auto text-sm font-normal tabular-nums text-muted-foreground"
                                >{{ selected[key].length }} / {{ exerciseGroups.length }}</span
                            >
                        </span>
                    </legend>
                    <label
                        v-for="{ label } in exerciseGroups"
                        :key="label"
                        class="-mx-2 flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-2 text-sm hover:bg-muted/60 has-[:disabled]:cursor-default md:min-h-9"
                    >
                        <input
                            v-model="selected[key]"
                            type="checkbox"
                            :value="label"
                            :disabled="isLast(selected[key], label)"
                            class="size-4 shrink-0 cursor-inherit accent-primary"
                        />
                        {{ t[label] }}
                    </label>
                </fieldset>
            </div>
        </CardContent>
    </Card>
</template>
