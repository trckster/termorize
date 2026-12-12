<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Send, Monitor } from '@lucide/vue'
import type { UserSettings } from '@/api/auth'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useI18n } from '@/composables/useI18n'
import { exerciseLabels, exerciseTypes, type ExerciseType } from '@/lib/exerciseTypes'

const props = defineProps<{ settings?: UserSettings }>()
const { t } = useI18n()
const sections = [
    { key: 'telegram_exercise_types', title: 'settingsExerciseBot', icon: Send },
    { key: 'quiz_exercise_types', title: 'settingsExerciseQuiz', icon: Monitor },
] as const

function selections() {
    return {
        telegram_exercise_types: [...(props.settings?.telegram_exercise_types ?? exerciseTypes)],
        quiz_exercise_types: [...(props.settings?.quiz_exercise_types ?? exerciseTypes)],
    }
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
        exerciseTypes.some((type) => selected.value[key].includes(type) !== saved[key].includes(type))
    )
    return changed ? selected.value : null
})

function isLast(types: ExerciseType[], type: ExerciseType) {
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
                                >{{ selected[key].length }} / {{ exerciseTypes.length }}</span
                            >
                        </span>
                    </legend>
                    <label
                        v-for="type in exerciseTypes"
                        :key="type"
                        class="-mx-2 flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-2 text-sm hover:bg-muted/60 has-[:disabled]:cursor-default md:min-h-9"
                    >
                        <input
                            v-model="selected[key]"
                            type="checkbox"
                            :value="type"
                            :disabled="isLast(selected[key], type)"
                            class="size-4 shrink-0 cursor-inherit accent-primary"
                        />
                        {{ t[exerciseLabels[type]] }}
                    </label>
                </fieldset>
            </div></CardContent
        >
    </Card>
</template>
