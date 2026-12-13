<template>
    <main class="px-4 py-4 sm:px-6 sm:py-8">
        <div class="max-w-6xl mx-auto">
            <div class="mb-6 flex flex-col gap-4 sm:mb-8 sm:flex-row sm:items-center sm:justify-between">
                <h1 class="text-2xl font-semibold tracking-tight text-foreground sm:text-3xl sm:font-bold">
                    {{ t.vocabularyTitle }}
                </h1>
                <Dialog v-model:open="isAddDialogOpen">
                    <DialogTrigger as-child>
                        <Button class="min-h-11 w-full sm:w-auto" aria-keyshortcuts="Control+E">
                            <Plus class="h-4 w-4 mr-2" />
                            {{ t.vocabularyAddButton }}
                            <Kbd
                                aria-hidden="true"
                                class="ml-2 bg-primary-foreground/15 px-1.5 text-[10px] text-primary-foreground ring-1 ring-inset ring-primary-foreground/20"
                                >Ctrl + E</Kbd
                            >
                        </Button>
                    </DialogTrigger>
                    <DialogContent class="sm:max-w-md">
                        <DialogHeader>
                            <DialogTitle>{{ t.vocabularyDialogTitle }}</DialogTitle>
                            <DialogDescription>
                                {{ t.vocabularyDialogDescription }}
                            </DialogDescription>
                        </DialogHeader>
                        <form @submit.prevent="handleAdd" class="space-y-4 py-4">
                            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <div class="space-y-2">
                                    <label for="vocab-word1" class="text-sm font-medium">{{ t.vocabularyWord1 }}</label>
                                    <input
                                        id="vocab-word1"
                                        v-model="newTranslation.word1"
                                        type="text"
                                        :placeholder="t.vocabularyWord1Placeholder"
                                        maxlength="500"
                                        class="min-h-11 w-full rounded-md border border-border bg-background px-3 py-2 text-base text-foreground placeholder-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary sm:text-sm"
                                    />
                                </div>
                                <div class="space-y-2">
                                    <label class="text-sm font-medium">{{ t.vocabularyLanguage1 }}</label>
                                    <LanguageSelector
                                        v-model="newTranslation.language1"
                                        :placeholder="t.vocabularySelectLanguagePlaceholder"
                                        :disabled-values="[newTranslation.language2]"
                                        :aria-label="t.vocabularyLanguage1"
                                        :empty-text="t.languageSelectorNoResults"
                                    />
                                </div>
                            </div>
                            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <div class="space-y-2">
                                    <label for="vocab-word2" class="text-sm font-medium">{{ t.vocabularyWord2 }}</label>
                                    <div class="relative">
                                        <input
                                            id="vocab-word2"
                                            v-model="newTranslation.word2"
                                            type="text"
                                            :placeholder="t.vocabularyWord2Placeholder"
                                            :aria-busy="isSuggestingTranslation"
                                            maxlength="500"
                                            class="min-h-11 w-full rounded-md border border-border bg-background px-3 py-2 pr-9 text-base text-foreground placeholder-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary sm:text-sm"
                                            @input="handleTranslationTargetInput"
                                        />
                                        <LoadingShape
                                            v-if="isSuggestingTranslation"
                                            class="pointer-events-none absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
                                        />
                                    </div>
                                </div>
                                <div class="space-y-2">
                                    <label class="text-sm font-medium">{{ t.vocabularyLanguage2 }}</label>
                                    <LanguageSelector
                                        v-model="newTranslation.language2"
                                        :placeholder="t.vocabularySelectLanguagePlaceholder"
                                        :disabled-values="[newTranslation.language1]"
                                        :aria-label="t.vocabularyLanguage2"
                                        :empty-text="t.languageSelectorNoResults"
                                    />
                                </div>
                            </div>
                            <DialogFooter class="justify-center sm:justify-center pt-4">
                                <Button type="submit" :disabled="isAdding || !isFormValid">
                                    <LoadingShape v-if="isAdding" class="mr-2 h-4 w-4" />
                                    {{ isAdding ? t.adding : t.vocabularyAddButton }}
                                </Button>
                            </DialogFooter>
                        </form>
                    </DialogContent>
                </Dialog>
            </div>

            <div class="mb-6 flex flex-col items-start gap-x-4 sm:flex-row sm:items-center">
                <div class="relative w-full max-w-md">
                    <input
                        id="vocabulary-search"
                        v-model="searchInput"
                        name="vocabulary-search"
                        type="text"
                        :placeholder="t.vocabularySearchPlaceholder"
                        :aria-label="t.vocabularySearchPlaceholder"
                        class="min-h-11 w-full rounded-md border border-border bg-background px-3 py-2 pr-9 text-base text-foreground placeholder-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary sm:text-sm"
                    />
                    <span
                        v-if="isLoadingVocabulary"
                        class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground"
                        role="status"
                    >
                        <LoadingShape aria-hidden="true" class="h-4 w-4" />
                        <span class="sr-only">{{ t.vocabularyLoading }}</span>
                    </span>
                </div>
                <label class="flex min-h-11 cursor-pointer items-center gap-2 text-sm font-medium text-foreground">
                    <input
                        v-model="showAll"
                        type="checkbox"
                        class="h-5 w-5 rounded border-border accent-primary focus:outline-none focus-visible:ring-2 focus-visible:ring-primary"
                    />
                    {{ t.vocabularyShowAll }}
                </label>
            </div>

            <div
                v-if="vocabularyErrorMessage"
                class="mb-6 rounded-xl border border-destructive/20 bg-destructive/5 px-4 py-3 text-sm text-destructive"
            >
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <span role="alert">{{ vocabularyErrorMessage }}</span>
                    <Button variant="outline" size="sm" @click="fetchVocabulary(currentPage)">{{
                        t.commonRetry
                    }}</Button>
                </div>
            </div>

            <div
                v-if="showAll && vocabulary.length > 0"
                :aria-label="t.vocabularyTitle"
                role="region"
                tabindex="0"
                class="mb-4 overflow-x-auto rounded-md border border-border bg-card focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            >
                <ul role="list" class="w-max min-w-full divide-y divide-border text-sm leading-5">
                    <li v-for="item in vocabulary" :key="item.id" class="whitespace-nowrap px-2 py-0.5">
                        <span
                            class="me-1"
                            role="img"
                            :aria-label="getLanguageName(item.translation.original.language)"
                            >{{ settingsStore.getFlag(item.translation.original.language) }}</span
                        >
                        <bdi :lang="item.translation.original.language" class="font-medium">{{
                            item.translation.original.word
                        }}</bdi>
                        <span aria-hidden="true" class="mx-2 text-muted-foreground">→</span>
                        <span
                            class="me-1"
                            role="img"
                            :aria-label="getLanguageName(item.translation.translation.language)"
                            >{{ settingsStore.getFlag(item.translation.translation.language) }}</span
                        >
                        <bdi :lang="item.translation.translation.language">{{ item.translation.translation.word }}</bdi>
                    </li>
                </ul>
            </div>

            <div
                v-else-if="vocabulary.length > 0"
                ref="vocabularyList"
                class="mb-6 grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_minmax(12rem,18rem)_auto]"
            >
                <div
                    v-for="item in vocabulary"
                    :key="item.id"
                    :aria-busy="deletingId === item.id"
                    :class="{ 'pointer-events-none': deletingId === item.id }"
                    class="group mb-2 grid min-w-0 grid-cols-1 items-center gap-4 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/50 lg:col-span-3 lg:grid-cols-subgrid"
                >
                    <div class="contents">
                        <!-- Part 1: Words -->
                        <div class="min-w-0 group-aria-busy:opacity-50">
                            <h3
                                class="grid min-w-0 grid-cols-1 gap-2 font-semibold text-foreground md:grid-cols-[minmax(0,5fr)_auto_minmax(0,7fr)] md:items-center"
                            >
                                <span class="flex w-full min-w-0 items-center gap-2">
                                    <span
                                        class="shrink-0 text-xl"
                                        role="img"
                                        :aria-label="getLanguageName(item.translation.original.language)"
                                        >{{ settingsStore.getFlag(item.translation.original.language) }}</span
                                    >
                                    <span
                                        :lang="item.translation.original.language"
                                        class="min-w-0 flex-1 break-words hyphens-auto text-sm leading-snug min-[400px]:text-base sm:text-lg"
                                        >{{ item.translation.original.word }}
                                        <PartOfSpeechLabel
                                            v-if="
                                                item.translation.original.part_of_speech !==
                                                item.translation.translation.part_of_speech
                                            "
                                            :value="item.translation.original.part_of_speech"
                                        />
                                    </span>
                                    <PronunciationButton
                                        :word-id="item.translation.original.id"
                                        :word="item.translation.original.word"
                                        :listen-label="t.pronunciationListen"
                                        :pause-label="t.pronunciationPause"
                                        :loading-label="t.pronunciationLoading"
                                        :error-label="t.pronunciationError"
                                    />
                                </span>
                                <span
                                    class="w-fit rotate-90 place-self-center text-muted-foreground md:rotate-0"
                                    aria-hidden="true"
                                    >→</span
                                >
                                <span class="flex w-full min-w-0 items-center gap-2">
                                    <span
                                        class="shrink-0 text-xl"
                                        role="img"
                                        :aria-label="getLanguageName(item.translation.translation.language)"
                                        >{{ settingsStore.getFlag(item.translation.translation.language) }}</span
                                    >
                                    <span
                                        :lang="item.translation.translation.language"
                                        class="min-w-0 flex-1 break-words hyphens-auto text-sm leading-snug min-[400px]:text-base sm:text-lg"
                                        >{{ item.translation.translation.word }}
                                        <PartOfSpeechLabel
                                            v-if="
                                                item.translation.original.part_of_speech !==
                                                item.translation.translation.part_of_speech
                                            "
                                            :value="item.translation.translation.part_of_speech"
                                        />
                                    </span>
                                    <PronunciationButton
                                        :word-id="item.translation.translation.id"
                                        :word="item.translation.translation.word"
                                        :listen-label="t.pronunciationListen"
                                        :pause-label="t.pronunciationPause"
                                        :loading-label="t.pronunciationLoading"
                                        :error-label="t.pronunciationError"
                                    />
                                </span>
                            </h3>
                            <PartOfSpeechLabel
                                v-if="
                                    item.translation.original.part_of_speech ===
                                    item.translation.translation.part_of_speech
                                "
                                :value="item.translation.original.part_of_speech"
                                class="mt-2"
                            />
                        </div>

                        <!-- Part 2: Progress -->
                        <div class="flex min-w-0 flex-col gap-3 group-aria-busy:opacity-50">
                            <div v-if="item.progress && item.progress.length > 0">
                                <div v-for="(prog, idx) in item.progress" :key="idx" class="w-full">
                                    <Progress :model-value="prog.knowledge" class="h-2" />
                                    <div class="flex justify-between items-center mt-1">
                                        <span class="text-xs text-muted-foreground capitalize">{{
                                            getProgressTypeLabel(prog.type)
                                        }}</span>
                                        <span class="text-xs font-medium">{{ Math.round(prog.knowledge) }}%</span>
                                    </div>
                                </div>
                            </div>
                            <div v-else class="text-sm text-muted-foreground text-center py-2">
                                {{ t.vocabularyNoProgress }}
                            </div>
                        </div>

                        <!-- Part 3: Date and Delete -->
                        <div class="flex min-w-0 flex-wrap items-center justify-between gap-2 lg:justify-end">
                            <Tooltip>
                                <TooltipTrigger as-child>
                                    <span
                                        class="text-xs font-medium text-muted-foreground bg-secondary/50 px-2.5 py-1 rounded whitespace-nowrap group-aria-busy:opacity-50"
                                    >
                                        {{ formatRelativeTime(item.created_at) }}
                                    </span>
                                </TooltipTrigger>
                                <TooltipContent>
                                    <p>{{ t.vocabularyCreatedAt }} {{ formatDate(item.created_at) }}</p>
                                    <p v-if="item.mastered_at">
                                        {{ t.vocabularyMasteredAt }} {{ formatDate(item.mastered_at) }}
                                    </p>
                                </TooltipContent>
                            </Tooltip>
                            <VocabularyShare :item="item" />
                            <Dialog>
                                <Tooltip>
                                    <TooltipTrigger as-child>
                                        <DialogTrigger as-child>
                                            <Button
                                                variant="ghost"
                                                size="icon"
                                                class="hover:text-destructive hover:bg-destructive/10"
                                                :class="
                                                    deletingId === item.id
                                                        ? 'disabled:opacity-100 [&_svg]:size-6'
                                                        : 'text-muted-foreground md:opacity-0 md:group-hover:opacity-100 focus:opacity-100 transition-opacity'
                                                "
                                                :aria-label="`Delete ${item.translation.original.word} to ${item.translation.translation.word}`"
                                                :disabled="deletingId !== null"
                                                @click.capture.shift.stop="handleDelete(item.id)"
                                                @click.stop
                                            >
                                                <span v-if="deletingId === item.id" role="status">
                                                    <LoadingShape class="block size-6" />
                                                    <span class="sr-only">{{ t.deleting }}</span>
                                                </span>
                                                <Trash2 v-else class="h-4 w-4" />
                                            </Button>
                                        </DialogTrigger>
                                    </TooltipTrigger>
                                    <TooltipContent>{{ t.vocabularyDeleteHint }}</TooltipContent>
                                </Tooltip>
                                <DialogContent class="sm:max-w-md">
                                    <DialogHeader>
                                        <DialogTitle>{{ t.vocabularyDeleteDialogTitle }}</DialogTitle>
                                        <DialogDescription>
                                            {{ t.vocabularyDeleteConfirmPrefix
                                            }}<span class="font-medium text-foreground">{{
                                                item.translation.original.word
                                            }}</span>
                                            -
                                            <span class="font-medium text-foreground">{{
                                                item.translation.translation.word
                                            }}</span
                                            >{{ t.vocabularyDeleteConfirmSuffix }}
                                        </DialogDescription>
                                    </DialogHeader>
                                    <DialogFooter class="flex gap-2 sm:justify-end">
                                        <DialogClose as-child>
                                            <Button type="button" variant="secondary"> {{ t.cancel }} </Button>
                                        </DialogClose>
                                        <DialogClose as-child>
                                            <Button
                                                type="button"
                                                variant="destructive"
                                                @click="handleDelete(item.id)"
                                                :disabled="deletingId === item.id"
                                            >
                                                {{ t.delete }}
                                            </Button>
                                        </DialogClose>
                                    </DialogFooter>
                                </DialogContent>
                            </Dialog>
                        </div>
                    </div>
                </div>
            </div>

            <div
                v-else-if="!isLoadingVocabulary && !vocabularyErrorMessage"
                class="mb-8 flex min-h-72 flex-col items-center justify-center rounded-2xl border border-dashed border-border bg-card/50 px-6 text-center"
            >
                <h2 class="text-xl font-semibold text-foreground">
                    {{ search ? t.vocabularyNoResultsTitle : t.vocabularyEmptyTitle }}
                </h2>
                <p class="mt-2 max-w-md text-sm text-muted-foreground">
                    {{ search ? t.vocabularyNoResultsDescription : t.vocabularyEmptyDescription }}
                </p>
                <Button v-if="!search" class="mt-5" @click="isAddDialogOpen = true">
                    <Plus class="mr-2 h-4 w-4" />
                    {{ t.vocabularyAddButton }}
                </Button>
            </div>

            <div v-if="vocabularyTotal > 0" class="space-y-3">
                <p class="text-center text-sm text-muted-foreground">
                    {{ t.vocabularyTotalCount }}: {{ formatNumber(vocabularyTotal) }}
                </p>

                <Pagination
                    v-if="!showAll"
                    v-slot="{ page }"
                    :total="paginationData.total"
                    :items-per-page="paginationData.page_size"
                    :sibling-count="1"
                    show-edges
                    :default-page="1"
                    :page="currentPage"
                    @update:page="handlePageChange"
                >
                    <PaginationContent v-slot="{ items }" class="flex justify-center gap-1">
                        <template v-for="(item, index) in items">
                            <PaginationItem v-if="item.type === 'page'" :key="index" :value="item.value" as-child>
                                <Button class="h-11 w-11 p-0" :variant="item.value === page ? 'default' : 'outline'">
                                    {{ item.value }}
                                </Button>
                            </PaginationItem>
                            <PaginationEllipsis v-else :key="item.type + index" :index="index" />
                        </template>
                    </PaginationContent>
                </Pagination>
            </div>
        </div>
    </main>
</template>

<script setup lang="ts">
import LoadingShape from '@/components/LoadingShape.vue'
import VocabularyShare from '@/components/VocabularyShare.vue'
import PartOfSpeechLabel from '@/components/PartOfSpeechLabel.vue'
import { vocabularyApi, type VocabularyItem } from '@/api/vocabulary.ts'
import { translationApi } from '@/api/translation.ts'
import { onBeforeUnmount, onMounted, ref, shallowRef, computed, watch } from 'vue'
import { useAuthStore } from '@/stores/auth.ts'
import { useSettingsStore } from '@/stores/settings.ts'
import { useI18n } from '@/composables/useI18n'
import LanguageSelector from '@/components/LanguageSelector.vue'
import PronunciationButton from '@/components/PronunciationButton.vue'
import { Pagination, PaginationContent, PaginationItem, PaginationEllipsis } from '@/components/ui/pagination'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { Button } from '@/components/ui/button'
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog'
import type { PaginationData } from '@/api/pagination.ts'
import { formatRelativeTime, formatDate, formatNumber } from '@/lib/utils.ts'
import { Progress } from '@/components/ui/progress'
import { Kbd } from '@/components/ui/kbd'
import { Trash2, Plus } from '@lucide/vue'
import { useToast } from '@/composables/useToast.ts'
import { createTranslationAutofill } from '@/lib/translationAutofill.ts'
import { isEditableVocabularyShortcut } from '@/lib/translationPageState.ts'

const { t } = useI18n()

const vocabularyPageSize = 20
const allWordsPageSize = 1000
const vocabulary = shallowRef<VocabularyItem[]>([])
const currentPage = ref(1)
const showAll = ref(false)
const defaultPaginationData = (): PaginationData => ({
    page: 1,
    page_size: vocabularyPageSize,
    total: 0,
    total_pages: 0,
})
const paginationData = ref<PaginationData>(defaultPaginationData())
const vocabularyTotal = computed(() => (showAll.value ? vocabulary.value.length : paginationData.value.total))
const vocabularyList = ref<HTMLElement | null>(null)
const deletingId = ref<string | null>(null)
const isAddDialogOpen = ref(false)
const isAdding = ref(false)
const isSuggestingTranslation = ref(false)
const isLoadingVocabulary = ref(false)
const vocabularyErrorMessage = ref('')
const searchInput = ref('')
const search = ref('')
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
let latestVocabularyRequestId = 0

const authStore = useAuthStore()
const settingsStore = useSettingsStore()

const getLanguageName = (code: string) =>
    settingsStore.languageOptions.find((l) => l.code === code)?.name || code.toUpperCase()

const getProgressTypeLabel = (type: VocabularyItem['progress'][number]['type']) => {
    switch (type) {
        case 'translation':
            return t.value.vocabularyProgressTranslation
        default:
            return type
    }
}

type NewTranslationForm = {
    word1: string
    word2: string
    language1: string
    language2: string
}

const defaultNewTranslation = (): NewTranslationForm => ({
    word1: '',
    word2: '',
    language1: authStore.user?.settings.translation_source_language || 'en',
    language2:
        authStore.user?.settings.translation_target_language === authStore.user?.settings.translation_source_language
            ? authStore.user?.settings.translation_source_language === 'en'
                ? 'ru'
                : 'en'
            : authStore.user?.settings.translation_target_language || 'ru',
})

const newTranslation = ref<NewTranslationForm>(defaultNewTranslation())

const translationAutofill = createTranslationAutofill({
    translate: async ({ text, sourceLanguage, targetLanguage }) => {
        const result = await translationApi.translate({
            from_word: text,
            from_language: sourceLanguage,
            to_language: targetLanguage,
        })
        return result.translation
    },
    onSuggestion: (suggestion) => {
        newTranslation.value.word2 = suggestion
    },
    onLoadingChange: (isLoading) => {
        isSuggestingTranslation.value = isLoading
    },
    onError: (error) => {
        console.error('Failed to suggest a vocabulary translation:', error)
    },
})

const isFormValid = computed(() => {
    return newTranslation.value.word1.trim().length > 0 && newTranslation.value.word2.trim().length > 0
})

const resetForm = () => {
    newTranslation.value = defaultNewTranslation()
}

watch(isAddDialogOpen, (isOpen) => {
    if (isOpen) {
        resetForm()
        translationAutofill.activate()
    } else {
        translationAutofill.deactivate()
    }
})

watch(
    [() => newTranslation.value.word1, () => newTranslation.value.language1, () => newTranslation.value.language2],
    ([text, sourceLanguage, targetLanguage]) => {
        translationAutofill.queue({ text, sourceLanguage, targetLanguage })
    }
)

const handleTranslationTargetInput = () => {
    translationAutofill.markTargetEdited()
}

watch(searchInput, (value) => {
    if (searchDebounceTimer) {
        clearTimeout(searchDebounceTimer)
    }

    searchDebounceTimer = setTimeout(() => {
        const nextSearch = value.trim()
        if (nextSearch === search.value) {
            return
        }

        search.value = nextSearch
    }, 350)
})

watch([search, showAll], ([query], [previousQuery]) => {
    vocabulary.value = []
    paginationData.value = defaultPaginationData()
    void fetchVocabulary(query === previousQuery ? currentPage.value : 1)
})

const { addToast } = useToast()

const handleAdd = async () => {
    if (!isFormValid.value) return

    isAdding.value = true
    try {
        await vocabularyApi.addVocabulary(
            newTranslation.value.word1.trim(),
            newTranslation.value.word2.trim(),
            newTranslation.value.language1,
            newTranslation.value.language2
        )
        isAddDialogOpen.value = false
        resetForm()
        await fetchVocabulary(currentPage.value)

        addToast({
            title: t.value.vocabularyToastSuccessTitle,
            description: t.value.vocabularyToastSuccessDescription,
            variant: 'success',
            duration: 3000,
        })
    } catch (error) {
        const apiError = error as { status?: number }
        if (apiError.status === 409) {
            addToast({
                title: t.value.vocabularyToastAlreadyExistsTitle,
                description: t.value.vocabularyToastAlreadyExistsDescription,
                duration: 3000,
            })
            return
        }
        addToast({
            title: t.value.vocabularyToastErrorTitle,
            description: t.value.vocabularyToastErrorDescription,
            variant: 'destructive',
            duration: 5000,
        })
    } finally {
        isAdding.value = false
    }
}

const fetchVocabulary = async (page: number) => {
    const requestId = ++latestVocabularyRequestId
    const shouldShowAll = showAll.value
    const query = search.value || undefined
    const pageSize = shouldShowAll ? allWordsPageSize : vocabularyPageSize
    isLoadingVocabulary.value = true
    currentPage.value = page
    vocabularyErrorMessage.value = ''

    try {
        const items = new Map<string, VocabularyItem>()
        let nextPage = shouldShowAll ? 1 : page
        let pagination: PaginationData

        do {
            const response = await vocabularyApi.getVocabulary(nextPage, pageSize, query)
            if (requestId !== latestVocabularyRequestId) return
            if (!response?.pagination || !Array.isArray(response.data)) {
                throw new Error('Invalid vocabulary response')
            }

            for (const item of response.data) {
                items.set(item.id, item)
            }
            pagination = response.pagination
            nextPage++
        } while (shouldShowAll && nextPage <= pagination.total_pages)

        vocabulary.value = [...items.values()]
        paginationData.value = pagination
    } catch {
        if (requestId !== latestVocabularyRequestId) return
        vocabulary.value = []
        paginationData.value = defaultPaginationData()
        vocabularyErrorMessage.value = t.value.vocabularyLoadErrorDescription
    } finally {
        if (requestId === latestVocabularyRequestId) {
            isLoadingVocabulary.value = false
        }
    }
}

const handlePageChange = async (page: number) => {
    await fetchVocabulary(page)
}

const animateDeletedWord = async () => {
    const list = vocabularyList.value
    const row = list?.querySelector<HTMLElement>(':scope > [aria-busy="true"]')
    if (!row?.animate || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

    // Keep the content at its original size while the next row closes the gap.
    const height = `${row.offsetHeight}px`
    const marginBottom = getComputedStyle(row).marginBottom
    const animation = row.animate(
        [
            { height, opacity: 1, marginBottom },
            { height, opacity: 0, marginBottom, offset: 0.4, easing: 'ease-out' },
            { height, opacity: 0, marginBottom: `-${height}` },
        ],
        { duration: 320 }
    )
    await animation.finished.catch(() => {})
}

const handleDelete = async (id: string) => {
    deletingId.value = id
    try {
        await vocabularyApi.deleteVocabulary(id)
        await animateDeletedWord()
        vocabulary.value = vocabulary.value.filter((item) => item.id !== id)
        await fetchVocabulary(currentPage.value)
    } catch (error) {
        console.error('Failed to delete vocabulary item:', error)
        addToast({
            title: t.value.toastErrorTitle,
            description: t.value.vocabularyDeleteErrorDescription,
            variant: 'destructive',
            duration: 5000,
        })
    } finally {
        deletingId.value = null
    }
}

const handleShortcut = (event: KeyboardEvent) => {
    if (!isEditableVocabularyShortcut(event)) {
        return
    }

    event.preventDefault()

    if (isAddDialogOpen.value || (event.target instanceof Element && event.target.closest('[role="dialog"]'))) {
        return
    }

    isAddDialogOpen.value = true
}

onMounted(async () => {
    window.addEventListener('keydown', handleShortcut)
    await fetchVocabulary(1)
})

onBeforeUnmount(() => {
    latestVocabularyRequestId++
    window.removeEventListener('keydown', handleShortcut)
    translationAutofill.deactivate()
    if (searchDebounceTimer) {
        clearTimeout(searchDebounceTimer)
    }
})
</script>
