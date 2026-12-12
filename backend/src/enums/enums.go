package enums

type KnowledgeType string

const (
	KnowledgeTypeTranslation KnowledgeType = "translation"
)

type TranslationSource string

const (
	TranslationSourceUser       TranslationSource = "user"
	TranslationSourceDictionary TranslationSource = "dictionary"
	TranslationSourceGoogle     TranslationSource = "google"
	TranslationSourceLLM        TranslationSource = "llm"
	TranslationSourceIdiomLLM   TranslationSource = "idiom_llm"
)

type ExerciseType string

const (
	ExerciseTypeBasicDirect         ExerciseType = "basic/direct"
	ExerciseTypeBasicReversed       ExerciseType = "basic/reversed"
	ExerciseTypeChoiceDirect        ExerciseType = "choice/direct"
	ExerciseTypeChoiceReversed      ExerciseType = "choice/reversed"
	ExerciseTypeCharactersDirect    ExerciseType = "characters/direct"
	ExerciseTypeCharactersReversed  ExerciseType = "characters/reversed"
	ExerciseTypeAudioDirect         ExerciseType = "audio/direct"
	ExerciseTypeAudioReversed       ExerciseType = "audio/reversed"
	ExerciseTypeDescriptionDirect   ExerciseType = "description/direct"
	ExerciseTypeDescriptionReversed ExerciseType = "description/reversed"
	ExerciseTypeGapChoice           ExerciseType = "gap/choice"
	ExerciseTypeGapTyped            ExerciseType = "gap/typed"
	ExerciseTypeMatchPairs          ExerciseType = "match/pairs"
)

func AllExerciseTypes() []ExerciseType {
	return []ExerciseType{
		ExerciseTypeBasicDirect,
		ExerciseTypeBasicReversed,
		ExerciseTypeChoiceDirect,
		ExerciseTypeChoiceReversed,
		ExerciseTypeCharactersDirect,
		ExerciseTypeCharactersReversed,
		ExerciseTypeAudioDirect,
		ExerciseTypeAudioReversed,
		ExerciseTypeDescriptionDirect,
		ExerciseTypeDescriptionReversed,
		ExerciseTypeGapChoice,
		ExerciseTypeGapTyped,
		ExerciseTypeMatchPairs,
	}
}

func (t ExerciseType) IsGap() bool {
	return t == ExerciseTypeGapChoice || t == ExerciseTypeGapTyped
}

type ExerciseStatus string

const (
	ExerciseStatusPending    ExerciseStatus = "pending"
	ExerciseStatusInProgress ExerciseStatus = "inProgress"
	ExerciseStatusIgnored    ExerciseStatus = "ignored"
	ExerciseStatusCompleted  ExerciseStatus = "completed"
	ExerciseStatusFailed     ExerciseStatus = "failed"
)

type TelegramState string

const (
	TelegramStateNone               TelegramState = ""
	TelegramStateDeletingVocabulary TelegramState = "deletingVocabulary"
	TelegramStateAddingVocabulary   TelegramState = "addingVocabulary"
)
