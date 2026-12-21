export const aiUseCases: Record<string, { title: string; description: string }> = {
    description_generation: {
        title: 'Word clues',
        description: 'Writes a clue for a word using its translation to select the meaning.',
    },
    description_validation: {
        title: 'Clue checks',
        description:
            'Checks whether a clue reveals the answer or a related form. A true result means the clue is rejected.',
    },
    idiom_description: {
        title: 'Idiom meanings',
        description: 'Explains an idiom’s figurative meanings in its own language.',
    },
    idiom_translation: {
        title: 'Idiom translations',
        description: 'Translates the figurative meaning into another language.',
    },
    collection_generation: {
        title: 'Vocabulary collections',
        description: 'Creates a collection of word pairs from a written request.',
    },
    gap_generation: {
        title: 'Gap exercises',
        description: 'Writes a sentence with a missing word and three distractors.',
    },
    gap_validation: {
        title: 'Gap exercise checks',
        description: 'Checks the sentence, answer and distractors. A true result means the exercise is accepted.',
    },
    classification: {
        title: 'Word categories',
        description: 'Assigns a part of speech using the Decisions API. Low confidence becomes Unknown.',
    },
    speech: {
        title: 'Pronunciation',
        description: 'Generates spoken audio for a word or phrase.',
    },
    speech_fallback: {
        title: 'Backup pronunciation',
        description: 'Generates audio when the primary speech model fails. Tests call this model directly.',
    },
}

export function aiSettingValues(setting: {
    model: string
    reasoning: string
    voice: string
    response_format: string
    language_prompt: boolean
}) {
    return JSON.stringify([
        setting.model,
        setting.reasoning,
        setting.voice,
        setting.response_format,
        setting.language_prompt,
    ])
}
