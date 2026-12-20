package telegram

import (
	"fmt"
	"math/rand"
	"termorize/src/enums"
	"termorize/src/models"
)

const telegramMiniAppURL = "https://t.me/termorize_bot/app"

type BotTexts struct {
	Start          string
	Help           string
	Menu           string
	Pong           string
	UnknownCommand string

	CancelNothing string
	CancelDone    string

	NonPrivateChat string

	ExerciseOutdated                       string
	ExerciseCompleted                      string
	ExerciseFailed                         string
	ExerciseVocabularyDeleted              string
	ExerciseCancelledVocabularyDeleted     string
	ExerciseAudioCancelled                 string
	ExerciseDescriptionCancelled           string
	ExerciseDescriptionTranslation         string
	ExerciseDescriptionOriginal            string
	ExerciseUseButtons                     string
	ExerciseSuccess                        string
	ExerciseAlmost                         string
	ExerciseInvalid                        string
	ExerciseIDK                            string
	ExerciseAnswerPairFormat               string
	ExerciseTranslationKnowledgeUpFormat   string
	ExerciseTranslationKnowledgeDownFormat string
	KnownVocabularyRepetitionIntro         string
	AudioExerciseTitle                     string
	AudioExerciseCaptionFormat             string
	AudioExerciseCancelledCaptionFormat    string

	MatchExerciseTitle          string
	MatchProgressFormat         string
	MatchNotAMatchToast         string
	MatchSummaryCompleted       string
	MatchSummaryFailed          string
	MatchSummaryKnowledgeFormat string
	MatchPairDeletedVocabulary  string

	QuestionTranslateReplyFormat      string
	QuestionTranslateChoiceFormat     string
	QuestionTranslateCharactersFormat string
	QuestionGapChoiceFormat           string
	QuestionGapReplyFormat            string
	QuestionDescriptionReplyFormat    string

	MenuDeleteWord                   string
	MenuVocabularyEmpty              string
	MenuVocabularyLatestFormat       string
	MenuVocabularyMoreFormat         string
	MenuStatistics                   string
	MenuStatisticsTitle              string
	MenuStatisticsVocabulary         string
	MenuStatisticsExercises          string
	MenuStatisticsTotalFormat        string
	MenuStatisticsMasteredFormat     string
	MenuStatisticsInProgressFormat   string
	MenuStatisticsPendingFormat      string
	MenuStatisticsStreakFormat       string
	MenuStatisticsSuccessfulFormat   string
	MenuStatisticsUnsuccessfulFormat string
	MenuSettingsTitle                string
	MenuSettingsSystemLanguage       string
	MenuSettingsLearningLanguage     string
	MenuSettingsDailyExercises       string
	MenuSettingsDailyIdiom           string
	MenuSettingsEnabled              string
	MenuSettingsDisabled             string
	MenuSettingsFullVersionNote      string
	MenuWhatsGoingOn                 string
	TranslationPairTitle             string
	TranslationPairDescription       string

	ChooseLanguage string

	AddVocabularyFirstFormat   string
	AddVocabularyDone          string
	AddVocabularyExists        string
	AddVocabularyInvalid       string
	AddVocabularyTooManyColons string

	DeleteCompletedFormat string
	DeleteAmbiguous       string
	DeleteNotFound        string

	VocabularyAutoAddedSuffix   string
	VocabularyManualAddedSuffix string

	ButtonOpenApp                         string
	ButtonAddTranslation                  string
	ButtonDeleteWord                      string
	ButtonVocabulary                      string
	ButtonStatistics                      string
	ButtonSettings                        string
	ButtonChangeSystemLanguage            string
	ButtonChangeLearningLanguage          string
	ButtonEnableDailyExercises            string
	ButtonDisableDailyExercises           string
	ButtonEnableDailyIdiom                string
	ButtonDisableDailyIdiom               string
	ButtonWhatsGoingOn                    string
	ButtonBack                            string
	ButtonCancel                          string
	ButtonExerciseIDK                     string
	ButtonIdiomTranslate                  string
	ButtonIdiomExplain                    string
	ButtonIdiomDismiss                    string
	ButtonVocabularyAdd                   string
	ButtonVocabularyDelete                string
	ButtonListen                          string
	ButtonIgnoreAudioLanguageFormat       string
	ButtonRemoveAudioLanguageFormat       string
	ButtonIgnoreDescriptionLanguageFormat string
	ButtonRemoveDescriptionLanguageFormat string
	ButtonChangeSourceLanguage            string
	ButtonChangeTargetLanguage            string
	ButtonSwapDirection                   string
	LanguageNames                         map[enums.Language]string

	ButtonChangeLanguagePrefix string

	ExerciseReminderPhrases []string
}

var botTextsEn = BotTexts{
	Start: "Welcome to *Termorize*.\n\n" +
		"Here you can:\n" +
		"- translate words and short phrases\n" +
		"- save custom translations to your vocabulary\n" +
		"- practice on the website\n" +
		"- receive automatic exercises in Telegram\n" +
		"- review statistics and adjust learning settings",
	Help:           "Use /menu to open the main menu.",
	Menu:           "📌 *Menu* 📌",
	Pong:           "pong",
	UnknownCommand: "Unknown command! Use /menu",

	CancelNothing: "Nothing to cancel!",
	CancelDone:    "Current action cancelled 👌",

	NonPrivateChat: "Nah... Don't feel like answering here rn",

	ExerciseOutdated:                       "This exercise is outdated 🕰️",
	ExerciseCompleted:                      "This exercise is already successfully completed 🗸",
	ExerciseFailed:                         "This exercise was already attempted and failed 😔",
	ExerciseVocabularyDeleted:              "This exercise can’t be completed because one of its vocabulary entries was deleted 🗑️",
	ExerciseCancelledVocabularyDeleted:     "This exercise was cancelled because its vocabulary was deleted 🗑️",
	ExerciseAudioCancelled:                 "This audio exercise was cancelled and is no longer scored.",
	ExerciseDescriptionCancelled:           "This description exercise was cancelled and is no longer scored.",
	ExerciseDescriptionTranslation:         "Description translation:",
	ExerciseDescriptionOriginal:            "Original description:",
	ExerciseUseButtons:                     "Use one of the buttons below.",
	ExerciseSuccess:                        "That's right! ✅",
	ExerciseAlmost:                         "Almost! The correct answer is:",
	ExerciseInvalid:                        "Not quite... ❌",
	ExerciseIDK:                            "Alright, answer is:",
	ExerciseAnswerPairFormat:               "%s %s — %s %s",
	ExerciseTranslationKnowledgeUpFormat:   "Translation knowledge: *%d%%* 📈",
	ExerciseTranslationKnowledgeDownFormat: "Translation knowledge: *%d%%* 📉",
	KnownVocabularyRepetitionIntro:         "Repetition!",
	AudioExerciseTitle:                     "Listening exercise",
	AudioExerciseCaptionFormat:             "Listen and translate into %s.\n\nReply directly to this audio.",
	AudioExerciseCancelledCaptionFormat:    "Listen and translate into %s.\n\nExercise was cancelled.",

	MatchExerciseTitle:          "🧩 *Match the pairs*",
	MatchProgressFormat:         "Matched %d/%d",
	MatchNotAMatchToast:         "Not a match",
	MatchSummaryCompleted:       "🧩 Match complete! ✅",
	MatchSummaryFailed:          "🧩 Match finished 👌",
	MatchSummaryKnowledgeFormat: "Pairs matched: *%d/%d*",
	MatchPairDeletedVocabulary:  "(deleted word)",

	QuestionTranslateReplyFormat:      "Translate word *%s* to %s\n\n(answer with reply)",
	QuestionTranslateChoiceFormat:     "Translate word *%s* to %s\n\nChoose one of the options below.",
	QuestionTranslateCharactersFormat: "Translate word *%s* to %s\n\nBuild the answer from the characters below.",
	QuestionGapChoiceFormat:           "*Fill the Gap* · %s\n\n%s\n\nChoose the missing word or expression.",
	QuestionGapReplyFormat:            "*Fill the Gap* · %s\n\n%s\n\nReply with the missing word or expression.",
	QuestionDescriptionReplyFormat:    "Guess the word described below in %s:\n\n%s\n\n(answer with reply)",

	MenuDeleteWord:                   "Send the word you want to delete from vocabulary 🗑️",
	MenuVocabularyEmpty:              "Your vocabulary is empty for now. Add some translations!",
	MenuVocabularyLatestFormat:       "Latest translations (%d):",
	MenuVocabularyMoreFormat:         "And %d more translations are in your vocabulary.\nFull vocabulary is available on the website.",
	MenuStatistics:                   "📊 *Statistics*",
	MenuStatisticsTitle:              "📊 *Statistics*",
	MenuStatisticsVocabulary:         "📚 *Vocabulary*",
	MenuStatisticsExercises:          "📝 *Exercises*",
	MenuStatisticsTotalFormat:        "🧠 Total: *%d*",
	MenuStatisticsMasteredFormat:     "🏆 Mastered: *%d*",
	MenuStatisticsInProgressFormat:   "🌱 In Progress: *%d*",
	MenuStatisticsPendingFormat:      "⏳ Pending: *%d*",
	MenuStatisticsStreakFormat:       "Daily streak (days): *%d* · Best: *%d*",
	MenuStatisticsSuccessfulFormat:   "✅ Successful: *%d*",
	MenuStatisticsUnsuccessfulFormat: "❌ Unsuccessful: *%d*",
	MenuSettingsTitle:                "⚙️ *Settings*",
	MenuSettingsSystemLanguage:       "System Language",
	MenuSettingsLearningLanguage:     "Main Learning Language",
	MenuSettingsDailyExercises:       "Daily Exercises",
	MenuSettingsDailyIdiom:           "Daily Idiom",
	MenuSettingsEnabled:              "Enabled",
	MenuSettingsDisabled:             "Disabled",
	MenuSettingsFullVersionNote:      "All settings are available on the website!",
	TranslationPairTitle:             "*Translation pair*",
	TranslationPairDescription:       "This pair is used for quick translations and new vocabulary.",
	MenuWhatsGoingOn: "*Termorize* is a vocabulary trainer that works in both Telegram and the web app.\n\n" +
		"You can use it to:\n" +
		"- translate words and short phrases\n" +
		"- add your own word pairs to vocabulary\n" +
		"- browse and use ready-made collections\n" +
		"- create your own collections\n" +
		"- share collections with others via invite links\n" +
		"- review saved vocabulary and learning progress\n" +
		"- practice with exercises on the website\n" +
		"- receive automatic Telegram exercises on your schedule\n" +
		"- change interface language and learning settings\n\n" +
		"Use *Open App* for the full experience, or stay in the bot for quick actions.",

	ChooseLanguage: "Choose language:",

	AddVocabularyFirstFormat:   "Send translation separated by colon (from *%s* to *%s*).\n\nExample — *river:река*",
	AddVocabularyDone:          "Translation added ✅",
	AddVocabularyExists:        "Current translation already exists in vocabulary",
	AddVocabularyInvalid:       "Invalid format. Send translation as word1:word2",
	AddVocabularyTooManyColons: "Invalid format. Use only one colon to separate word and translation",

	DeleteCompletedFormat: "Deleted: %s — %s ✅",
	DeleteAmbiguous:       "Several translations match that word. Send the exact pair as word1:word2.",
	DeleteNotFound:        "Word not found ❌",

	VocabularyAutoAddedSuffix:   "\n\nIt was added to your vocabulary",
	VocabularyManualAddedSuffix: "\n\nSuccessfully added to your vocabulary",

	ButtonOpenApp:                         "Open App 🌐",
	ButtonAddTranslation:                  "Add Translation",
	ButtonDeleteWord:                      "Delete Translation",
	ButtonVocabulary:                      "Your Vocabulary",
	ButtonStatistics:                      "Statistics",
	ButtonSettings:                        "Settings",
	ButtonChangeSystemLanguage:            "Change System Language",
	ButtonChangeLearningLanguage:          "Change Learning Language",
	ButtonEnableDailyExercises:            "Enable Daily Exercises",
	ButtonDisableDailyExercises:           "Disable Daily Exercises",
	ButtonEnableDailyIdiom:                "Enable Daily Idiom",
	ButtonDisableDailyIdiom:               "Disable Daily Idiom",
	ButtonWhatsGoingOn:                    "About",
	ButtonBack:                            "Back",
	ButtonCancel:                          "Cancel",
	ButtonExerciseIDK:                     "Don't know",
	ButtonIdiomTranslate:                  "Translate",
	ButtonIdiomExplain:                    "Show explanations",
	ButtonIdiomDismiss:                    "Dismiss",
	ButtonVocabularyAdd:                   "Add to vocabulary",
	ButtonVocabularyDelete:                "Delete from vocabulary",
	ButtonListen:                          "Listen",
	ButtonIgnoreAudioLanguageFormat:       "Don't send me audio in %s",
	ButtonRemoveAudioLanguageFormat:       "Remove %s from ignored",
	ButtonIgnoreDescriptionLanguageFormat: "Don't send descriptions in %s",
	ButtonRemoveDescriptionLanguageFormat: "Allow descriptions in %s",
	ButtonChangeSourceLanguage:            "Change source",
	ButtonChangeTargetLanguage:            "Change target",
	ButtonSwapDirection:                   "Swap direction",
	LanguageNames: map[enums.Language]string{
		enums.LanguageEn: "English",
		enums.LanguageRu: "Russian",
		enums.LanguageIt: "Italian",
		enums.LanguageDe: "German",
		enums.LanguageEs: "Spanish",
		enums.LanguageFr: "French",
		enums.LanguagePl: "Polish",
		enums.LanguageTr: "Turkish",
		enums.LanguagePt: "Portuguese",
		enums.LanguageUk: "Ukrainian",
	},

	ButtonChangeLanguagePrefix: "Change ",

	ExerciseReminderPhrases: []string{
		"You are one answer away from finishing this one.",
		"Give this exercise a quick finish",
		"Come back and close this one thx",
		"Friendly reminder",
		"This one is almost entirely lost, save it",
		"If you don't know translation, there's button",
		"A little bit of your attention is required here. Thanks.",
		"You are going to finish this one, right?..\n\nRight?",
		"You forgot something!",
		"Don't ruin your stats, answer this!",
		"⌛",
		"I've had a call from heaven, they're missing their most diligent angel... Wanna finish the task?",
	},
}

var botTextsRu = BotTexts{
	Start: "Добро пожаловать в *Termorize*.\n\n" +
		"Здесь можно:\n" +
		"- переводить слова и короткие фразы\n" +
		"- сохранять свои переводы в словарь\n" +
		"- практиковаться на сайте\n" +
		"- получать автоматические упражнения в Telegram\n" +
		"- смотреть статистику и настраивать обучение",
	Help:           "Используй /menu, чтобы открыть главное меню.",
	Menu:           "📌 *Меню* 📌",
	Pong:           "pong",
	UnknownCommand: "Неизвестная команда! Используй /menu",

	CancelNothing: "Нечего отменять!",
	CancelDone:    "Текущее действие отменено 👌",

	NonPrivateChat: "Нет... Не хочу отвечать здесь",

	ExerciseOutdated:                       "Это упражнение устарело 🕰️",
	ExerciseCompleted:                      "Это упражнение уже успешно выполнено ✅",
	ExerciseFailed:                         "Это упражнение уже было выполнено с ошибкой 😔",
	ExerciseVocabularyDeleted:              "Это упражнение нельзя выполнить, потому что одно из его слов было удалено из словаря 🗑️",
	ExerciseCancelledVocabularyDeleted:     "Это упражнение отменено, потому что его слово было удалено из словаря 🗑️",
	ExerciseAudioCancelled:                 "Это аудиоупражнение отменено и больше не влияет на результат.",
	ExerciseDescriptionCancelled:           "Это упражнение с описанием отменено и больше не влияет на результат.",
	ExerciseDescriptionTranslation:         "Перевод описания:",
	ExerciseDescriptionOriginal:            "Исходное описание:",
	ExerciseUseButtons:                     "Используй одну из кнопок ниже.",
	ExerciseSuccess:                        "Правильно! ✅",
	ExerciseAlmost:                         "Почти! Правильный ответ:",
	ExerciseInvalid:                        "Не совсем... ❌",
	ExerciseIDK:                            "Хорошо, ответ:",
	ExerciseAnswerPairFormat:               "%s %s — %s %s",
	ExerciseTranslationKnowledgeUpFormat:   "Знание перевода: *%d%%* 📈",
	ExerciseTranslationKnowledgeDownFormat: "Знание перевода: *%d%%* 📉",
	KnownVocabularyRepetitionIntro:         "Повторение!",
	AudioExerciseTitle:                     "Упражнение на слух",
	AudioExerciseCaptionFormat:             "Прослушай и переведи. Язык ответа: %s.\n\nОтветь непосредственно на это аудио.",
	AudioExerciseCancelledCaptionFormat:    "Прослушай и переведи. Язык ответа: %s.\n\nУпражнение отменено.",

	MatchExerciseTitle:          "🧩 *Сопоставь пары*",
	MatchProgressFormat:         "Сопоставлено %d/%d",
	MatchNotAMatchToast:         "Не пара",
	MatchSummaryCompleted:       "🧩 Сопоставление завершено! ✅",
	MatchSummaryFailed:          "🧩 Сопоставление завершено 👌",
	MatchSummaryKnowledgeFormat: "Совпало пар: *%d/%d*",
	MatchPairDeletedVocabulary:  "(удалённое слово)",

	QuestionTranslateReplyFormat:      "Переведи слово *%s* на %s\n\n(ответь реплаем)",
	QuestionTranslateChoiceFormat:     "Переведи слово *%s* на %s\n\nВыбери один из вариантов ниже.",
	QuestionTranslateCharactersFormat: "Переведи слово *%s* на %s\n\nСобери ответ из символов ниже.",
	QuestionGapChoiceFormat:           "*Заполни пропуск* · %s\n\n%s\n\nВыбери пропущенное слово или выражение.",
	QuestionGapReplyFormat:            "*Заполни пропуск* · %s\n\n%s\n\nПришли пропущенное слово или выражение в ответ на это сообщение.",
	QuestionDescriptionReplyFormat:    "Угадай слово по описанию на языке %s:\n\n%s\n\n(ответь реплаем)",

	MenuDeleteWord:                   "Отправь слово, которое хочешь удалить из словаря 🗑️",
	MenuVocabularyEmpty:              "Твой словарь пока пуст. Добавь несколько переводов!",
	MenuVocabularyLatestFormat:       "Последние переводы (%d):",
	MenuVocabularyMoreFormat:         "И еще %d переводов есть в словаре.\nПолный список доступен на сайте.",
	MenuStatistics:                   "📊 *Статистика*",
	MenuStatisticsTitle:              "📊 *Статистика*",
	MenuStatisticsVocabulary:         "📚 *Словарь*",
	MenuStatisticsExercises:          "📝 *Упражнения*",
	MenuStatisticsTotalFormat:        "🧠 Всего: *%d*",
	MenuStatisticsMasteredFormat:     "🏆 Освоено: *%d*",
	MenuStatisticsInProgressFormat:   "🌱 В процессе: *%d*",
	MenuStatisticsPendingFormat:      "⏳ В ожидании: *%d*",
	MenuStatisticsStreakFormat:       "Серия (дней): *%d* · Рекорд: *%d*",
	MenuStatisticsSuccessfulFormat:   "✅ Успешно: *%d*",
	MenuStatisticsUnsuccessfulFormat: "❌ Неуспешно: *%d*",
	MenuSettingsTitle:                "⚙️ *Настройки*",
	MenuSettingsSystemLanguage:       "Язык Системы",
	MenuSettingsLearningLanguage:     "Основной язык обучения",
	MenuSettingsDailyExercises:       "Ежедневные Упражнения",
	MenuSettingsDailyIdiom:           "Ежедневная идиома",
	MenuSettingsEnabled:              "Включены",
	MenuSettingsDisabled:             "Выключены",
	MenuSettingsFullVersionNote:      "Полная версия настроек доступна на сайте.",
	TranslationPairTitle:             "*Языковая пара*",
	TranslationPairDescription:       "Эта пара используется для быстрых переводов и добавления новых слов.",
	MenuWhatsGoingOn: "*Termorize* — это сервис для изучения слов, который работает и в Telegram, и в веб-приложении.\n\n" +
		"Здесь можно:\n" +
		"- переводить слова и короткие фразы\n" +
		"- добавлять свои пары слов в словарь\n" +
		"- просматривать и использовать готовые подборки\n" +
		"- создавать собственные коллекции\n" +
		"- делиться коллекциями с другими по ссылке-приглашению\n" +
		"- смотреть сохраненный словарь и прогресс обучения\n" +
		"- практиковаться в упражнениях на сайте\n" +
		"- получать автоматические упражнения в Telegram по расписанию\n" +
		"- менять язык интерфейса и настройки обучения\n\n" +
		"Для полного функционала нажми *Открыть приложение*, а для быстрых действий можно остаться в боте.",

	ChooseLanguage: "Выбери язык:",

	AddVocabularyFirstFormat:   "Отправь перевод через двоеточие (с *%s* на *%s*).\n\nПример — *river:река*",
	AddVocabularyDone:          "Перевод добавлен ✅",
	AddVocabularyExists:        "Такой перевод уже есть в словаре",
	AddVocabularyInvalid:       "Неверный формат. Отправь перевод как слово1:слово2",
	AddVocabularyTooManyColons: "Неверный формат. Используй только одно двоеточие для разделения слова и перевода",

	DeleteCompletedFormat: "Удалено: %s — %s ✅",
	DeleteAmbiguous:       "Найдено несколько переводов. Отправь точную пару как слово1:слово2.",
	DeleteNotFound:        "Слово не найдено ❌",

	VocabularyAutoAddedSuffix:   "\n\nДобавлено в твой словарь",
	VocabularyManualAddedSuffix: "\n\nУспешно добавлено в словарь",

	ButtonOpenApp:                         "Открыть приложение 🌐",
	ButtonAddTranslation:                  "Добавить перевод",
	ButtonDeleteWord:                      "Удалить перевод",
	ButtonVocabulary:                      "Мой словарь",
	ButtonStatistics:                      "Статистика",
	ButtonSettings:                        "Настройки",
	ButtonChangeSystemLanguage:            "Изменить Язык Системы",
	ButtonChangeLearningLanguage:          "Изменить язык обучения",
	ButtonEnableDailyExercises:            "Включить Ежедневные Упражнения",
	ButtonDisableDailyExercises:           "Выключить Ежедневные Упражнения",
	ButtonEnableDailyIdiom:                "Включить ежедневную идиому",
	ButtonDisableDailyIdiom:               "Выключить ежедневную идиому",
	ButtonWhatsGoingOn:                    "О проекте",
	ButtonBack:                            "Назад",
	ButtonCancel:                          "Отмена",
	ButtonExerciseIDK:                     "Не знаю",
	ButtonIdiomTranslate:                  "Перевести",
	ButtonIdiomExplain:                    "Показать объяснения",
	ButtonIdiomDismiss:                    "Скрыть кнопки",
	ButtonVocabularyAdd:                   "Добавить в словарь",
	ButtonVocabularyDelete:                "Удалить из словаря",
	ButtonListen:                          "Слушать",
	ButtonIgnoreAudioLanguageFormat:       "Не присылать аудио. Язык: %s",
	ButtonRemoveAudioLanguageFormat:       "Разрешить аудио. Язык: %s",
	ButtonIgnoreDescriptionLanguageFormat: "Не присылать описания. Язык: %s",
	ButtonRemoveDescriptionLanguageFormat: "Разрешить описания. Язык: %s",
	ButtonChangeSourceLanguage:            "Сменить исходный",
	ButtonChangeTargetLanguage:            "Сменить целевой",
	ButtonSwapDirection:                   "Поменять направление",
	LanguageNames: map[enums.Language]string{
		enums.LanguageEn: "Английский",
		enums.LanguageRu: "Русский",
		enums.LanguageIt: "Итальянский",
		enums.LanguageDe: "Немецкий",
		enums.LanguageEs: "Испанский",
		enums.LanguageFr: "Французский",
		enums.LanguagePl: "Польский",
		enums.LanguageTr: "Турецкий",
		enums.LanguagePt: "Португальский",
		enums.LanguageUk: "Украинский",
	},

	ButtonChangeLanguagePrefix: "Изменить ",

	ExerciseReminderPhrases: []string{
		"Давай давай ДАВАЙ давай давай",
		"Одно упражнение потерялось",
		"У тебя получится — заверши, пожалуйста",
		"Тут ещё один вопросик остался",
		"Ты же помнишь перевод?",
		"Вот тут надо доработать. Спасибо.",
		"Если не знаешь перевод, там есть кнопка.",
		"Если на это не ответить, оно истечёт :с",
		"Дружеское напоминание",
		"Я понимаю, у тебя были дела. Теперь надо ответить",
		"Не порти статистику, доделай упражнение",
		"⌛",
		"Звонили из рая, передали, что от них сбежал самый прилежный ангел... Закончишь задачку?",
	},
}

func GetBotTexts(lang enums.Language) BotTexts {
	if lang == enums.LanguageRu {
		return botTextsRu
	}
	return botTextsEn
}

func localizedLanguageName(language enums.Language, texts BotTexts) string {
	if name := texts.LanguageNames[language]; name != "" {
		return name
	}
	return language.DisplayName()
}

func localizedLanguageWithFlag(language enums.Language, texts BotTexts) string {
	return language.Flag() + " " + localizedLanguageName(language, texts)
}

func formatTranslationPair(sourceLanguage, targetLanguage enums.Language, texts BotTexts) string {
	return localizedLanguageWithFlag(sourceLanguage, texts) + " → " + localizedLanguageWithFlag(targetLanguage, texts)
}

func buildTranslationPairText(sourceLanguage, targetLanguage enums.Language, texts BotTexts) string {
	return fmt.Sprintf(
		"%s\n\n%s\n\n%s",
		texts.TranslationPairTitle,
		texts.TranslationPairDescription,
		formatTranslationPair(sourceLanguage, targetLanguage, texts),
	)
}

func BuildBasicExerciseQuestion(
	originalWord string,
	translationWord string,
	originalLanguage enums.Language,
	translationLanguage enums.Language,
	exerciseType enums.ExerciseType,
	texts BotTexts,
) string {
	if exerciseType == enums.ExerciseTypeBasicReversed ||
		exerciseType == enums.ExerciseTypeChoiceReversed ||
		exerciseType == enums.ExerciseTypeCharactersReversed ||
		exerciseType == enums.ExerciseTypeAudioReversed {
		return buildTranslateQuestionText(translationWord, localizedLanguageWithFlag(originalLanguage, texts), exerciseType, texts)
	}

	return buildTranslateQuestionText(originalWord, localizedLanguageWithFlag(translationLanguage, texts), exerciseType, texts)
}

func BuildKnownVocabularyRepetitionQuestion(question string, texts BotTexts) string {
	return texts.KnownVocabularyRepetitionIntro + "\n\n" + question
}

func BuildDescriptionExerciseQuestion(description string, language enums.Language, texts BotTexts) string {
	return fmt.Sprintf(
		texts.QuestionDescriptionReplyFormat,
		escapeTelegramMarkdown(localizedLanguageWithFlag(language, texts)),
		escapeTelegramMarkdown(description),
	)
}

func buildTranslateQuestionText(word string, language string, exerciseType enums.ExerciseType, texts BotTexts) string {
	format := texts.QuestionTranslateReplyFormat
	if exerciseType == enums.ExerciseTypeChoiceDirect || exerciseType == enums.ExerciseTypeChoiceReversed {
		format = texts.QuestionTranslateChoiceFormat
	} else if exerciseType == enums.ExerciseTypeCharactersDirect || exerciseType == enums.ExerciseTypeCharactersReversed {
		format = texts.QuestionTranslateCharactersFormat
	}

	return fmt.Sprintf(format, escapeTelegramMarkdown(word), escapeTelegramMarkdown(language))
}

func buildAddVocabularyFirstText(systemLanguage string, mainLearningLanguage string, texts BotTexts) string {
	return fmt.Sprintf(texts.AddVocabularyFirstFormat, systemLanguage, mainLearningLanguage)
}

func BuildSettingsText(settings models.UserSettings, texts BotTexts) string {
	dailyExercisesStatus := texts.MenuSettingsDisabled
	if settings.Telegram.DailyQuestionsEnabled {
		dailyExercisesStatus = texts.MenuSettingsEnabled
	}
	dailyIdiomStatus := texts.MenuSettingsDisabled
	if settings.Telegram.DailyIdiomEnabled {
		dailyIdiomStatus = texts.MenuSettingsEnabled
	}

	return fmt.Sprintf(
		"%s\n\n%s: %s\n\n%s: %s\n\n%s: %s\n\n%s: %s\n\n%s",
		texts.MenuSettingsTitle,
		texts.MenuSettingsSystemLanguage,
		localizedLanguageWithFlag(settings.SystemLanguage, texts),
		texts.MenuSettingsLearningLanguage,
		localizedLanguageWithFlag(settings.MainLearningLanguage, texts),
		texts.MenuSettingsDailyExercises,
		dailyExercisesStatus,
		texts.MenuSettingsDailyIdiom,
		dailyIdiomStatus,
		texts.MenuSettingsFullVersionNote,
	)
}

func BuildExerciseReminderText(texts BotTexts) string {
	if len(texts.ExerciseReminderPhrases) == 0 {
		return "Finish this exercise."
	}

	return texts.ExerciseReminderPhrases[rand.Intn(len(texts.ExerciseReminderPhrases))]
}
