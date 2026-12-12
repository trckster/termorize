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

export const exerciseTypes = Object.keys(exerciseLabels) as ExerciseType[]
