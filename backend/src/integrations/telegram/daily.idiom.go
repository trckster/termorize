package telegram

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"strings"
	"termorize/src/enums"
	"termorize/src/logger"
	"termorize/src/models"
	"termorize/src/services"
)

func SendDailyIdiom(user models.User, daily services.DailyIdiomResponse) error {
	// Share the frontend's cached description and generation rules. A failure
	// leaves delivery retryable instead of sending an incomplete message.
	description, err := services.GetDailyIdiomDescription(context.Background(), daily.Idiom.ID)
	if err != nil {
		return err
	}
	title := "Idiom of the day"
	if user.Settings.SystemLanguage == enums.LanguageRu {
		title = "Идиома дня"
	}
	return SendMessageWithInlineKeyboard(user.TelegramID, title+"\n\n"+daily.Language.Flag()+" "+daily.Idiom.Word+"\n\n"+description.Description,
		buildIdiomKeyboard(daily.Idiom.ID, GetBotTexts(user.Settings.SystemLanguage), ""))
}

func handleIdiomCallback(callback *callbackQuery, payload []string) error {
	if callback == nil || callback.From == nil || callback.Message == nil || callback.Message.Chat.ID != callback.From.ID ||
		(len(payload) != 2 && len(payload) != 3) {
		return nil
	}
	action := payload[0]
	switch action {
	case "add", "translate":
	case "dismiss": // Older messages still have this button.
		if len(payload) != 2 {
			return nil
		}
	case "languages", "back":
		if len(payload) != 3 {
			return nil
		}
	default:
		return nil
	}
	id, err := uuid.Parse(payload[1])
	if err != nil {
		return nil
	}
	user, err := services.GetUserByTelegramID(callback.From.ID)
	if err != nil || user == nil {
		return err
	}
	t := GetBotTexts(user.Settings.SystemLanguage)
	if action == "dismiss" {
		return editMessageInlineKeyboardTolerant(callback.Message.Chat.ID, callback.Message.MessageID, [][]inlineKeyboardButton{})
	}
	// Resolve the actual selection's language (an older message may predate settings changes).
	daily, err := services.GetDailyIdiomSelection(id)
	if err != nil {
		return idiomFailure(callback, user, err, false)
	}
	target := services.IdiomTargetLanguage(user.Settings, daily.Language)
	// A preview pins the target so saving preserves the translation shown, even
	// if the user's language preferences change before they press Add.
	if len(payload) == 3 {
		target = enums.Language(payload[2])
		if !enums.IsSupportedLanguage(target) || target == daily.Language {
			return nil
		}
	}
	switch action {
	case "languages":
		return editMessageInlineKeyboardTolerant(callback.Message.Chat.ID, callback.Message.MessageID, buildIdiomLanguages(id, daily.Language, target, t))
	case "back":
		return editMessageInlineKeyboardTolerant(callback.Message.Chat.ID, callback.Message.MessageID, buildIdiomKeyboard(id, t, target))
	}
	translated, err := services.TranslateDailyIdiom(context.Background(), id, target)
	if err != nil {
		return idiomFailure(callback, user, err, false)
	}
	text := buildVocabularyTranslationText(daily.Language, translated.SourceWord, translated.TranslatedWord, target)
	if action == "translate" {
		original, explanation, err := services.GetBilingualIdiomDescription(context.Background(), daily, target)
		if err != nil {
			return idiomFailure(callback, user, err, false)
		}
		text += "\n\n" + daily.Language.Flag() + " " + original + "\n\n" + target.Flag() + " " + explanation
		return EditMessageTextWithInlineKeyboard(callback.Message.Chat.ID, callback.Message.MessageID, text, buildIdiomKeyboard(id, t, target))
	}
	_, err = services.CreateVocabularyByTranslation(user.ID, translated.TranslationID)
	if err != nil && !errors.Is(err, services.ErrVocabularyAlreadyExists) {
		return idiomFailure(callback, user, err, true)
	}
	suffix := t.VocabularyManualAddedSuffix
	if errors.Is(err, services.ErrVocabularyAlreadyExists) {
		suffix = "\n\n" + t.AddVocabularyExists
	}
	// Keep the expanded definitions without requesting their translation again.
	if strings.HasPrefix(callback.Message.Text, text+"\n\n"+daily.Language.Flag()+" ") {
		text = callback.Message.Text
	}
	text += suffix
	return EditMessageTextWithInlineKeyboard(callback.Message.Chat.ID, callback.Message.MessageID, text, [][]inlineKeyboardButton{})
}

func idiomFailure(callback *callbackQuery, user *models.User, err error, saving bool) error {
	logger.L().Warnw("failed to add daily idiom", "user_id", user.ID, "error", err)
	text := "Could not translate the idiom. Please try the button again."
	if saving {
		text = "Could not save the idiom. Please try the button again."
	}
	if user.Settings.SystemLanguage == enums.LanguageRu {
		text = "Не удалось перевести идиому. Нажмите кнопку ещё раз."
		if saving {
			text = "Не удалось сохранить идиому. Нажмите кнопку ещё раз."
		}
	}
	return SendMessage(callback.Message.Chat.ID, text)
}

// Keep each action on its own row so localized labels remain readable in Telegram.
func buildIdiomKeyboard(id uuid.UUID, t BotTexts, target enums.Language) [][]inlineKeyboardButton {
	key := id.String()
	first := inlineKeyboardButton{Text: t.ButtonIdiomTranslate, CallbackData: "idiom:translate:" + key}
	if target != "" {
		key += ":" + string(target)
		first = inlineKeyboardButton{Text: t.ButtonIdiomLanguage, CallbackData: "idiom:languages:" + key}
	}
	return [][]inlineKeyboardButton{{first}, {{Text: t.ButtonVocabularyAdd, CallbackData: "idiom:add:" + key}}}
}

func buildIdiomLanguages(id uuid.UUID, source, target enums.Language, t BotTexts) [][]inlineKeyboardButton {
	var rows [][]inlineKeyboardButton
	for _, lang := range enums.AllLanguageValues() {
		if lang == source || lang == target {
			continue
		}
		if len(rows) == 0 || len(rows[len(rows)-1]) == 2 {
			rows = append(rows, nil)
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], inlineKeyboardButton{Text: localizedLanguageWithFlag(lang, t), CallbackData: "idiom:translate:" + id.String() + ":" + string(lang)})
	}
	return append(rows, []inlineKeyboardButton{{Text: t.ButtonBack, CallbackData: "idiom:back:" + id.String() + ":" + string(target)}})
}
