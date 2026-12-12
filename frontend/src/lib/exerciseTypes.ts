import type { RandomExercise } from '@/api/exercises'

export type ExerciseType = RandomExercise['type']

export const exerciseLabels = {
    'basic/direct': 'exerciseTypeBasicDirect',
    'basic/reversed': 'exerciseTypeBasicReversed',
    'choice/direct': 'exerciseTypeChoiceDirect',
    'choice/reversed': 'exerciseTypeChoiceReversed',
    'characters/direct': 'exerciseTypeCharactersDirect',
    'characters/reversed': 'exerciseTypeCharactersReversed',
    'audio/direct': 'exerciseTypeAudioDirect',
    'audio/reversed': 'exerciseTypeAudioReversed',
    'description/direct': 'exerciseTypeDescriptionDirect',
    'description/reversed': 'exerciseTypeDescriptionReversed',
    'gap/choice': 'exerciseTypeGapChoice',
    'gap/typed': 'exerciseTypeGapTyped',
    'match/pairs': 'exerciseTypeMatchPairs',
} as const satisfies Record<ExerciseType, string>

export const exerciseGroups = [
    { label: 'exerciseTypeBasicDirect', types: ['basic/direct', 'basic/reversed'] },
    { label: 'exerciseTypeChoiceDirect', types: ['choice/direct', 'choice/reversed'] },
    { label: 'settingsExerciseCharacters', types: ['characters/direct', 'characters/reversed'] },
    { label: 'exerciseTypeAudioDirect', types: ['audio/direct', 'audio/reversed'] },
    { label: 'exerciseTypeDescriptionDirect', types: ['description/direct', 'description/reversed'] },
    { label: 'exerciseTypeGapChoice', types: ['gap/choice'] },
    { label: 'exerciseTypeGapTyped', types: ['gap/typed'] },
    { label: 'exerciseTypeMatchPairs', types: ['match/pairs'] },
] as const satisfies readonly { label: string; types: readonly ExerciseType[] }[]
