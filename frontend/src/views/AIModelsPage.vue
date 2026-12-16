<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import {
    adminApi,
    type AIModel,
    type AISetting,
    type AITestInput,
    type AITestResult,
    type AIUseCase,
} from '@/api/admin'
import { aiSettingValues, aiUseCases } from '@/lib/aiUseCases'
import { Button } from '@/components/ui/button'
import LoadingShape from '@/components/LoadingShape.vue'
import { useSettingsStore } from '@/stores/settings'

type TestRun = AITestResult & { candidate: AISetting; audioURL?: string; input: AITestInput }
const languageSettings = useSettingsStore()
const cases = ref<AIUseCase[]>([])
const saved = reactive<Record<string, AISetting>>({})
const drafts = reactive<Record<string, AISetting>>({})
const history = reactive<Record<string, TestRun[]>>({})
const selected = ref('description_generation')
const loading = ref(true)
const loadError = ref('')
const catalogError = ref('')
const models = ref<AIModel[]>([])
const search = ref('')
const busy = ref(false)
const testing = ref(false)
const message = ref('')
const error = ref('')
let disposed = false
const current = computed(() => cases.value.find((item) => item.id === selected.value))
const draft = computed(() => drafts[selected.value])
const info = computed(() => aiUseCases[selected.value])
const isSpeech = computed(() => current.value?.kind === 'speech')
const isGap = computed(() => ['gap_generation', 'gap_validation'].includes(selected.value))
const needsTranslation = computed(() =>
    ['description_generation', 'gap_generation', 'gap_validation'].includes(selected.value)
)
const needsTargetLanguage = computed(() => needsTranslation.value || selected.value === 'idiom_translation')
const candidateModel = computed(() => models.value.find((model) => model.id === draft.value?.model))
const changed = computed(() => draft.value && aiSettingValues(draft.value) !== aiSettingValues(saved[selected.value]))
const reasoningSupported = computed(() =>
    candidateModel.value?.supported_parameters?.some((p) => ['reasoning', 'reasoning_effort'].includes(p))
)
const compatibleModels = computed(() =>
    models.value
        .filter((model) => {
            if (!model.endpoints?.includes(current.value?.endpoint ?? '')) return false
            if (
                !model.architecture.input_modalities.includes('text') ||
                !model.architecture.output_modalities.includes(current.value?.kind ?? '')
            )
                return false
            if (
                current.value?.kind === 'text' &&
                !model.supported_parameters?.some((p) => ['response_format', 'structured_outputs'].includes(p))
            )
                return false
            return (
                model.id === draft.value?.model ||
                `${model.name} ${model.id}`.toLowerCase().includes(search.value.toLowerCase())
            )
        })
        .sort((a, b) => a.name.localeCompare(b.name))
)
const input = reactive<AITestInput>({
    text: 'deludente',
    language: 'it',
    translation: 'disappointing',
    translation_language: 'en',
    description: 'Descrive qualcosa che non soddisfa le aspettative.',
    sentence: 'Il risultato è stato ___ per tutti.',
    distractors: ['sorprendente', 'eccellente', 'perfetto'],
    previous_sentences: [],
    idiom: false,
})
const inputByCase = reactive<Record<string, AITestInput>>({})
const testInput = computed(() => {
    if (!inputByCase[selected.value]) {
        inputByCase[selected.value] = structuredClone({
            ...input,
            distractors: [...input.distractors],
            previous_sentences: [],
        })
        if (selected.value === 'collection_generation')
            inputByCase[selected.value].text = 'Five Italian–English word pairs about travel.'
        if (['idiom_description', 'idiom_translation'].includes(selected.value))
            inputByCase[selected.value].text = 'in bocca al lupo'
    }
    return inputByCase[selected.value]
})

function errorText(cause: unknown, fallback: string) {
    const body = (cause as { body?: { error?: string; message?: string } })?.body
    return body?.error || body?.message || fallback
}
async function loadCatalog() {
    catalogError.value = ''
    try {
        const result = await adminApi.getAIModels()
        if (!disposed) models.value = result
    } catch {
        if (!disposed) catalogError.value = 'Could not load the OpenRouter catalog. Retry to choose or test a model.'
    }
}
async function load() {
    loading.value = true
    loadError.value = ''
    try {
        const result = await adminApi.getAISettings()
        if (disposed) return
        cases.value = result.use_cases
        for (const setting of result.settings) {
            saved[setting.use_case] = { ...setting }
            drafts[setting.use_case] = { ...setting }
        }
    } catch {
        if (!disposed) loadError.value = 'Could not load model settings. Retry to continue.'
    } finally {
        if (!disposed) loading.value = false
    }
}
function chooseUseCase(id: string) {
    selected.value = id
    search.value = ''
    message.value = ''
    error.value = ''
}
function changeModel() {
    draft.value.reasoning = ''
    if (isSpeech.value) {
        draft.value.voice = candidateModel.value?.supported_voices?.[0] ?? ''
        draft.value.response_format = 'mp3'
    }
    message.value = ''
    error.value = ''
}
async function save(reset = false) {
    if (busy.value || testing.value) return
    const id = selected.value
    busy.value = true
    message.value = ''
    error.value = ''
    try {
        const result = reset ? await adminApi.resetAISetting(id) : await adminApi.saveAISetting({ ...draft.value })
        if (disposed) return
        saved[id] = { ...result }
        drafts[id] = { ...result }
        if (selected.value === id)
            message.value = reset ? 'Built-in settings restored.' : 'Saved. New requests will use these settings.'
    } catch (cause) {
        if (!disposed && selected.value === id)
            error.value = errorText(cause, 'Could not save settings. Retry to continue.')
    } finally {
        busy.value = false
    }
}
async function runTest() {
    if (testing.value || busy.value) return
    const id = selected.value
    const candidate = { ...draft.value }
    const sample = JSON.parse(JSON.stringify(testInput.value)) as AITestInput
    sample.previous_sentences = sample.previous_sentences.filter((sentence) => sentence.trim() !== '')
    testing.value = true
    error.value = ''
    try {
        const result = await adminApi.testAIUseCase(candidate, sample)
        if (disposed) return
        const run: TestRun = { ...result, candidate, input: sample }
        if (result.audio) {
            const bytes = Uint8Array.from(atob(result.audio), (char) => char.charCodeAt(0))
            run.audioURL = URL.createObjectURL(new Blob([bytes], { type: 'audio/mpeg' }))
        }
        const previous = history[id] ?? []
        history[id] = [run, ...previous].slice(0, 5)
        for (const removed of previous.slice(4)) if (removed.audioURL) URL.revokeObjectURL(removed.audioURL)
    } catch (cause) {
        if (!disposed && selected.value === id)
            error.value = errorText(cause, 'Could not run the test. Retry to continue.')
    } finally {
        testing.value = false
    }
}
const pretty = (value: unknown) => JSON.stringify(value, null, 2)
const price = (value: string) =>
    Number(value) >= 0 ? (Number(value) * 1_000_000).toLocaleString(undefined, { maximumFractionDigits: 3 }) : '—'
onMounted(() => {
    void load()
    void loadCatalog()
})
onBeforeUnmount(() => {
    disposed = true
    for (const runs of Object.values(history))
        for (const run of runs) if (run.audioURL) URL.revokeObjectURL(run.audioURL)
})
</script>

<template>
    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6 sm:py-8">
        <h2 class="text-2xl font-semibold">AI models</h2>
        <p class="mt-2 max-w-3xl text-sm text-muted-foreground">
            Choose a model for each task. Test a candidate with the same prompt used by the app, then save it when you
            are ready.
        </p>
        <p class="mt-2 max-w-3xl text-sm text-muted-foreground">
            Changes apply to new AI requests. Existing cached content stays available. Ordinary translations and
            language detection use Google Translate.
        </p>
        <div v-if="loading" class="mt-8 space-y-4" aria-label="Loading model settings">
            <LoadingShape class="h-10 w-full" /><LoadingShape class="h-64 w-full" />
        </div>
        <div v-else-if="loadError" class="mt-6" role="alert">
            <p>{{ loadError }}</p>
            <Button class="mt-3" variant="outline" @click="load">Retry settings</Button>
        </div>
        <div v-else-if="current && draft" class="mt-8 grid gap-8 lg:grid-cols-[15rem_minmax(0,1fr)]">
            <nav aria-label="AI tasks" class="flex gap-1 overflow-x-auto lg:block lg:space-y-1">
                <button
                    v-for="item in cases"
                    :key="item.id"
                    type="button"
                    :aria-current="selected === item.id ? 'page' : undefined"
                    class="shrink-0 rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring lg:w-full"
                    :class="selected === item.id ? 'bg-accent font-medium text-foreground' : 'text-muted-foreground'"
                    @click="chooseUseCase(item.id)"
                >
                    {{ aiUseCases[item.id]?.title ?? item.id
                    }}<span
                        v-if="aiSettingValues(drafts[item.id]) !== aiSettingValues(saved[item.id])"
                        class="ml-2 text-xs"
                        >{{ ' (unsaved)' }}</span
                    >
                </button>
            </nav>
            <section class="min-w-0 space-y-6" :aria-label="info?.title">
                <header>
                    <h3 class="text-xl font-semibold">{{ info?.title }}</h3>
                    <p class="mt-1 text-sm text-muted-foreground">{{ info?.description }}</p>
                    <p class="mt-3 break-all text-sm">
                        In use: <strong>{{ saved[selected].model }}</strong
                        ><span v-if="saved[selected].reasoning"> · reasoning {{ saved[selected].reasoning }}</span
                        ><span class="ml-2 text-muted-foreground">{{
                            saved[selected].custom ? 'Saved setting' : 'Built-in default'
                        }}</span>
                    </p>
                </header>
                <div v-if="catalogError" role="alert" class="rounded-md border border-destructive p-3 text-sm">
                    <p>{{ catalogError }}</p>
                    <Button class="mt-2" size="sm" variant="outline" @click="loadCatalog">Retry catalog</Button>
                </div>
                <form class="space-y-4" @submit.prevent="save()">
                    <fieldset :disabled="busy || testing" class="space-y-4">
                        <div class="grid gap-3 sm:grid-cols-2">
                            <label class="block text-sm font-medium"
                                >Find a model<input
                                    v-model="search"
                                    type="search"
                                    placeholder="Search name or provider"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            /></label>
                            <label class="block min-w-0 text-sm font-medium"
                                >Candidate model<select
                                    v-model="draft.model"
                                    required
                                    :disabled="!models.length"
                                    class="mt-1 h-10 w-full min-w-0 rounded-md border border-input bg-background px-3 font-normal focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                    @change="changeModel"
                                >
                                    <option
                                        v-if="!compatibleModels.some((m) => m.id === draft.model)"
                                        :value="draft.model"
                                    >
                                        {{ draft.model }} (not in catalog)
                                    </option>
                                    <option v-for="model in compatibleModels" :key="model.id" :value="model.id">
                                        {{ model.name }}
                                    </option>
                                </select></label
                            >
                        </div>
                        <p v-if="candidateModel && current.kind === 'text'" class="text-xs text-muted-foreground">
                            Catalog price per 1M tokens: ${{ price(candidateModel.pricing.prompt) }} input · ${{
                                price(candidateModel.pricing.completion)
                            }}
                            output. Actual test cost is shown when the provider reports it.
                        </p>
                        <label v-if="current.kind === 'text'" class="block max-w-xs text-sm font-medium"
                            >Reasoning effort<select
                                v-model="draft.reasoning"
                                :disabled="!reasoningSupported"
                                class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            >
                                <option value="">Model default</option>
                                <option
                                    v-for="level in ['none', 'minimal', 'low', 'medium', 'high', 'xhigh']"
                                    :key="level"
                                    :value="level"
                                >
                                    {{ level }}
                                </option></select
                            ><span class="mt-1 block text-xs font-normal text-muted-foreground"
                                >Available effort levels vary by model. Run a test to check support.</span
                            ></label
                        >
                        <div v-if="isSpeech" class="grid gap-4 sm:grid-cols-2">
                            <label class="block text-sm font-medium"
                                >Voice<input
                                    v-model="draft.voice"
                                    list="ai-voices"
                                    :required="selected !== 'speech_fallback'"
                                    maxlength="200"
                                    placeholder="Blank keeps built-in language voices"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring" /><datalist
                                    id="ai-voices"
                                >
                                    <option
                                        v-for="voice in candidateModel?.supported_voices ?? []"
                                        :key="voice"
                                        :value="voice"
                                    /></datalist
                            ></label>
                            <label class="block text-sm font-medium"
                                >Provider audio format<select
                                    v-model="draft.response_format"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    <option value="mp3">MP3</option>
                                    <option v-if="current.pcm_models?.includes(draft.model)" value="pcm">
                                        PCM (24 kHz, converted to MP3)
                                    </option>
                                </select></label
                            >
                            <label class="flex items-center gap-2 text-sm sm:col-span-2"
                                ><input
                                    v-model="draft.language_prompt"
                                    type="checkbox"
                                    class="h-4 w-4 accent-primary"
                                />Include the spoken language in the speech instruction</label
                            >
                        </div>
                        <p v-else-if="current.kind === 'text'" class="text-xs text-muted-foreground">
                            Saved candidates use the model’s sampling defaults. No output length cap is added.
                        </p>
                        <div class="flex flex-wrap items-center gap-3">
                            <Button type="submit" :disabled="!changed || !candidateModel">{{
                                busy ? 'Saving…' : 'Save for this task'
                            }}</Button
                            ><Button
                                type="button"
                                variant="outline"
                                :disabled="!saved[selected].custom && !changed"
                                @click="save(true)"
                                >Restore built-in default</Button
                            ><span v-if="changed" class="text-sm text-muted-foreground">Unsaved candidate</span>
                        </div>
                    </fieldset>
                </form>
                <p v-if="message" role="status" class="text-sm text-primary">{{ message }}</p>
                <p v-if="error" role="alert" class="text-sm text-destructive">{{ error }}</p>
                <form class="space-y-4 border-t border-border pt-6" @submit.prevent="runTest">
                    <h4 class="text-lg font-semibold">Test before saving</h4>
                    <p class="text-sm text-muted-foreground">
                        Each click makes one paid OpenRouter request for this task. It uses the candidate settings and
                        the app’s current prompt. Test content is not saved to the shared library; other pipeline steps
                        are tested separately.
                    </p>
                    <fieldset :disabled="testing || busy" class="space-y-4">
                        <label class="block text-sm font-medium"
                            >{{ selected === 'collection_generation' ? 'Collection request' : 'Word or phrase'
                            }}<textarea
                                v-model="testInput.text"
                                required
                                maxlength="4000"
                                rows="2"
                                class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 font-normal focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            />
                        </label>
                        <div class="grid gap-4 sm:grid-cols-2">
                            <label v-if="selected !== 'collection_generation'" class="block text-sm font-medium"
                                >Language<select
                                    v-model="testInput.language"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    <option
                                        v-for="lang in languageSettings.languageOptions"
                                        :key="lang.code"
                                        :value="lang.code"
                                    >
                                        {{ lang.name }}
                                    </option>
                                </select></label
                            >
                            <label v-if="needsTargetLanguage" class="block text-sm font-medium"
                                >Translation language<select
                                    v-model="testInput.translation_language"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                >
                                    <option
                                        v-for="lang in languageSettings.languageOptions"
                                        :key="lang.code"
                                        :value="lang.code"
                                    >
                                        {{ lang.name }}
                                    </option>
                                </select></label
                            >
                            <label v-if="needsTranslation" class="block text-sm font-medium sm:col-span-2"
                                >Translation<input
                                    v-model="testInput.translation"
                                    required
                                    maxlength="2000"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            /></label>
                        </div>
                        <label v-if="selected === 'description_validation'" class="block text-sm font-medium"
                            >Clue to check<textarea
                                v-model="testInput.description"
                                required
                                maxlength="2000"
                                rows="3"
                                class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 font-normal focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            />
                        </label>
                        <template v-if="isGap">
                            <label class="flex items-center gap-2 text-sm"
                                ><input v-model="testInput.idiom" type="checkbox" class="h-4 w-4 accent-primary" />The
                                answer is an idiom</label
                            >
                            <label class="block text-sm font-medium"
                                >Previous sentences (one per line, up to 10)<textarea
                                    :value="testInput.previous_sentences.join('\n')"
                                    rows="2"
                                    class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 font-normal focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                    @input="
                                        testInput.previous_sentences = (
                                            $event.target as HTMLTextAreaElement
                                        ).value.split('\n')
                                    "
                                />
                            </label>
                        </template>
                        <template v-if="selected === 'gap_validation'">
                            <label class="block text-sm font-medium"
                                >Sentence containing ___<input
                                    v-model="testInput.sentence"
                                    required
                                    maxlength="2000"
                                    class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            /></label>
                            <div class="grid gap-3 sm:grid-cols-3">
                                <label
                                    v-for="(_, index) in testInput.distractors"
                                    :key="index"
                                    class="block text-sm font-medium"
                                    >Distractor {{ index + 1
                                    }}<input
                                        v-model="testInput.distractors[index]"
                                        required
                                        maxlength="2000"
                                        class="mt-1 h-10 w-full rounded-md border border-input bg-background px-3 font-normal placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                /></label>
                            </div>
                        </template>
                        <Button type="submit" variant="outline" :disabled="!candidateModel">{{
                            testing ? 'Running test…' : 'Run paid test'
                        }}</Button>
                    </fieldset>
                    <p v-if="testing" role="status" class="text-sm text-muted-foreground">
                        Waiting for OpenRouter. You can compare the result below when it finishes.
                    </p>
                </form>
                <section aria-label="Test results" aria-live="polite" class="space-y-6">
                    <p v-if="!history[selected]?.length" class="text-sm text-muted-foreground">
                        No tests yet for this task. Results from up to five runs stay here while this page is open.
                    </p>
                    <article
                        v-for="(run, index) in history[selected] ?? []"
                        :key="index"
                        class="min-w-0 space-y-3 border-t border-border pt-5"
                    >
                        <h4 class="break-all font-medium">
                            {{ run.candidate.model
                            }}<span v-if="run.candidate.reasoning"> · {{ run.candidate.reasoning }}</span>
                        </h4>
                        <p class="text-sm tabular-nums text-muted-foreground">
                            {{ (run.duration_ms / 1000).toFixed(2) }} s<span v-if="run.provider">
                                · {{ run.provider }}</span
                            ><span v-if="(run.usage?.prompt_tokens ?? run.usage?.input_tokens) != null">
                                · {{ run.usage?.prompt_tokens ?? run.usage?.input_tokens }} input tokens</span
                            ><span v-if="(run.usage?.completion_tokens ?? run.usage?.output_tokens) != null">
                                · {{ run.usage?.completion_tokens ?? run.usage?.output_tokens }} output tokens</span
                            ><span v-if="run.usage?.completion_tokens_details?.reasoning_tokens != null">
                                ({{ run.usage.completion_tokens_details.reasoning_tokens }} reasoning)</span
                            ><span v-if="run.usage?.cost != null"> · ${{ run.usage.cost.toFixed(6) }}</span>
                        </p>
                        <p v-if="run.error" role="alert" class="break-words text-sm text-destructive">
                            {{ run.error }}
                        </p>
                        <audio
                            v-else-if="run.audioURL"
                            :src="run.audioURL"
                            controls
                            preload="none"
                            class="w-full max-w-md"
                            :aria-label="`Test pronunciation from ${run.candidate.model}`"
                        />
                        <pre
                            v-else
                            class="max-h-96 overflow-auto whitespace-pre-wrap break-words rounded-md bg-muted p-4 text-sm"
                            >{{ pretty(run.output) }}</pre>
                        <details class="text-sm">
                            <summary
                                class="cursor-pointer rounded-sm text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            >
                                Prompt and request sent to OpenRouter
                            </summary>
                            <pre
                                class="mt-3 max-h-96 overflow-auto whitespace-pre-wrap break-words rounded-md bg-muted p-4 text-xs"
                                >{{ pretty(run.request) }}</pre>
                        </details>
                    </article>
                </section>
            </section>
        </div>
    </main>
</template>
