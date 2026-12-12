package telegram

import (
	"errors"
	"fmt"
	"strings"
	"termorize/src/enums"
	"termorize/src/logger"
	"termorize/src/services"

	"github.com/google/uuid"
)

const telegramParseModeMarkdown = "Markdown"

var telegramMarkdownEscaper = strings.NewReplacer(
	`\`, `\\`,
	`_`, `\_`,
	`*`, `\*`,
	"`", "\\`",
	`[`, `\[`,
)

type sendMessageRequest struct {
	ChatID           int64       `json:"chat_id"`
	Text             string      `json:"text"`
	ParseMode        string      `json:"parse_mode,omitempty"`
	ReplyToMessageID *int64      `json:"reply_to_message_id,omitempty"`
	ReplyMarkup      interface{} `json:"reply_markup,omitempty"`
}

type sendMessageResponse struct {
	OK          bool    `json:"ok"`
	Result      message `json:"result"`
	Description string  `json:"description,omitempty"`
	ErrorCode   int     `json:"error_code,omitempty"`
}

type inlineKeyboardMarkup struct {
	InlineKeyboard [][]inlineKeyboardButton `json:"inline_keyboard"`
}

type inlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

type answerCallbackQueryRequest struct {
	CallbackQueryID string `json:"callback_query_id"`
	Text            string `json:"text,omitempty"`
	ShowAlert       bool   `json:"show_alert,omitempty"`
}

type answerCallbackQueryResponse struct {
	OK bool `json:"ok"`
}

type editMessageReplyMarkupRequest struct {
	ChatID      int64                 `json:"chat_id"`
	MessageID   int64                 `json:"message_id"`
	ReplyMarkup *inlineKeyboardMarkup `json:"reply_markup"`
}

type editMessageReplyMarkupResponse struct {
	OK bool `json:"ok"`
}

type editMessageTextRequest struct {
	ChatID      int64                 `json:"chat_id"`
	MessageID   int64                 `json:"message_id"`
	Text        string                `json:"text"`
	ParseMode   string                `json:"parse_mode,omitempty"`
	ReplyMarkup *inlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type editMessageTextResponse struct {
	OK bool `json:"ok"`
}

type editMessageCaptionRequest struct {
	ChatID      int64                 `json:"chat_id"`
	MessageID   int64                 `json:"message_id"`
	Caption     string                `json:"caption"`
	ParseMode   string                `json:"parse_mode,omitempty"`
	ReplyMarkup *inlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type editMessageCaptionResponse struct {
	OK bool `json:"ok"`
}

func SendMessage(chatID int64, text string) error {
	messageRequest := sendMessageRequest{ChatID: chatID, Text: text}
	_, err := sendMessage(messageRequest)
	return err
}

func SendMessageMarkdown(chatID int64, text string) error {
	messageRequest := sendMessageRequest{ChatID: chatID, Text: text, ParseMode: telegramParseModeMarkdown}
	_, err := sendMessage(messageRequest)
	return err
}

func SendMessageWithInlineKeyboard(chatID int64, text string, keyboard [][]inlineKeyboardButton) error {
	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        text,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}
	_, err := sendMessage(messageRequest)
	return err
}

func SendMessageWithInlineKeyboardMarkdown(chatID int64, text string, keyboard [][]inlineKeyboardButton) error {
	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}
	_, err := sendMessage(messageRequest)
	return err
}

func SendBasicExerciseMessage(chatID int64, text string, exerciseID uuid.UUID, texts BotTexts) (*int64, error) {
	return sendTextExerciseMessage(chatID, text, [][]inlineKeyboardButton{{
		{Text: texts.ButtonExerciseIDK, CallbackData: callbackTypeExercise + ":" + exerciseActionIDK + ":" + exerciseID.String()},
	}})
}

func SendGapExerciseMessage(chatID int64, exerciseID uuid.UUID, sentence string, language enums.Language, options []string, texts BotTexts) (*int64, error) {
	name := escapeTelegramMarkdown(localizedLanguageWithFlag(language, texts))
	prompt := escapeTelegramMarkdown(sentence)
	if len(options) == 0 {
		return SendBasicExerciseMessage(chatID, fmt.Sprintf(texts.QuestionGapReplyFormat, name, prompt), exerciseID, texts)
	}
	return sendTextExerciseMessage(chatID, fmt.Sprintf(texts.QuestionGapChoiceFormat, name, prompt), buildGapKeyboard(exerciseID, options))
}

func SendDescriptionExerciseMessage(chatID int64, text string, exerciseID uuid.UUID, language enums.Language, showSuggestion bool, texts BotTexts) (*int64, error) {
	return sendTextExerciseMessage(chatID, text, buildDescriptionExerciseKeyboard(exerciseID, language, showSuggestion, texts))
}

func sendTextExerciseMessage(chatID int64, text string, keyboard [][]inlineKeyboardButton) (*int64, error) {
	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}

	response, err := sendMessage(messageRequest)
	if err != nil {
		return nil, err
	}

	if response == nil {
		return nil, nil
	}

	messageID := response.Result.MessageID
	return &messageID, nil
}

func editCancelledDescriptionExerciseMessage(chatID, messageID int64, text string, exerciseID uuid.UUID, language enums.Language, texts BotTexts) error {
	return editMessageTextTolerant(editMessageTextRequest{
		ChatID:    chatID,
		MessageID: messageID,
		Text:      text + "\n\n" + texts.ExerciseDescriptionCancelled,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: buildDescriptionUndoKeyboard(
			exerciseID,
			language,
			texts,
		)},
	})
}

func SendChoiceExerciseMessage(chatID int64, text string, exerciseID uuid.UUID, options []services.ExerciseOption, _ BotTexts) (*int64, error) {
	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: buildExerciseKeyboard(exerciseID, options)},
	}

	response, err := sendMessage(messageRequest)
	if err != nil {
		return nil, err
	}

	if response == nil {
		return nil, nil
	}

	messageID := response.Result.MessageID
	return &messageID, nil
}

func SendCharacterExerciseMessage(chatID int64, text string, exerciseID uuid.UUID, board *services.CharacterBoardState, texts BotTexts) (*int64, error) {
	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        buildCharacterBoardText(text, board),
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: buildCharacterKeyboard(exerciseID, board, texts)},
	}

	response, err := sendMessage(messageRequest)
	if err != nil {
		return nil, err
	}

	if response == nil {
		return nil, nil
	}

	messageID := response.Result.MessageID
	return &messageID, nil
}

func SendMatchExerciseMessage(chatID int64, exerciseID uuid.UUID, cards []services.ExerciseMatchCard, order []int, texts BotTexts) (*int64, error) {
	board := &services.MatchBoardState{
		Order:        order,
		Cards:        cards,
		Pending:      -1,
		Resolved:     map[uuid.UUID]string{},
		CardWrong:    map[string]int{},
		MatchedCount: 0,
	}

	messageRequest := sendMessageRequest{
		ChatID:      chatID,
		Text:        buildMatchBoardText(board, texts),
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: buildMatchKeyboard(exerciseID, board)},
	}

	response, err := sendMessage(messageRequest)
	if err != nil {
		return nil, err
	}

	if response == nil {
		return nil, nil
	}

	messageID := response.Result.MessageID
	return &messageID, nil
}

func SendReplyMessage(chatID int64, text string, replyToMessageID int64) error {
	messageRequest := sendMessageRequest{
		ChatID:           chatID,
		Text:             text,
		ReplyToMessageID: &replyToMessageID,
	}
	_, err := sendMessage(messageRequest)
	return err
}

func EditMessageTextWithInlineKeyboard(chatID int64, messageID int64, text string, keyboard [][]inlineKeyboardButton) error {
	request := editMessageTextRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}

	return editMessageText(request)
}

func EditMessageTextWithInlineKeyboardMarkdown(chatID int64, messageID int64, text string, keyboard [][]inlineKeyboardButton) error {
	request := editMessageTextRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}

	return editMessageText(request)
}

func editMessageText(request editMessageTextRequest) error {
	response, err := CallAPI[editMessageTextResponse]("editMessageText", request)
	if err != nil {
		return err
	}

	if !response.OK {
		return errors.New("telegram editMessageText response not ok")
	}

	return nil
}

func editMessageTextTolerant(request editMessageTextRequest) error {
	err := editMessageText(request)
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}

	return err
}

func editMessageCaptionTolerant(request editMessageCaptionRequest) error {
	response, err := CallAPI[editMessageCaptionResponse]("editMessageCaption", request)
	if err != nil {
		if strings.Contains(err.Error(), "message is not modified") {
			return nil
		}
		return err
	}

	if !response.OK {
		return errors.New("telegram editMessageCaption response not ok")
	}

	return nil
}

func EditMatchBoardMessage(chatID int64, messageID int64, text string, keyboard [][]inlineKeyboardButton) error {
	return editMessageTextTolerant(editMessageTextRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	})
}

func EditCharacterBoardMessage(chatID int64, messageID int64, text string, keyboard [][]inlineKeyboardButton) error {
	return editMessageTextTolerant(editMessageTextRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ParseMode:   telegramParseModeMarkdown,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	})
}

func buildCharacterBoardText(questionText string, board *services.CharacterBoardState) string {
	if board == nil {
		return questionText
	}

	slots := make([]string, len(board.Characters))
	for index := range slots {
		slots[index] = "＿"
	}
	for position, canonical := range board.Chosen {
		if position >= len(slots) || canonical < 0 || canonical >= len(board.Characters) {
			continue
		}
		slots[position] = escapeTelegramMarkdown(displayCharacter(board.Characters[canonical]))
	}

	return questionText + "\n\n" + strings.Join(slots, " ")
}

// escapeTelegramMarkdown escapes user-controlled text embedded in Telegram's
// legacy Markdown parse mode. Inline keyboard button text is plain text and
// must not be passed through this function.
func escapeTelegramMarkdown(text string) string {
	return telegramMarkdownEscaper.Replace(text)
}

func answerTelegramCallbackQuery(callbackQueryID string) error {
	response, err := CallAPI[answerCallbackQueryResponse]("answerCallbackQuery", answerCallbackQueryRequest{CallbackQueryID: callbackQueryID})
	if err != nil {
		return err
	}

	if !response.OK {
		return errors.New("telegram answerCallbackQuery response not ok")
	}

	return nil
}

func answerTelegramCallbackQueryWithText(callbackQueryID string, text string) error {
	response, err := CallAPI[answerCallbackQueryResponse]("answerCallbackQuery", answerCallbackQueryRequest{CallbackQueryID: callbackQueryID, Text: text})
	if err != nil {
		return err
	}

	if !response.OK {
		return errors.New("telegram answerCallbackQuery response not ok")
	}

	return nil
}

func sendMessage(messageRequest sendMessageRequest) (*sendMessageResponse, error) {
	response, err := CallAPI[sendMessageResponse]("sendMessage", messageRequest)
	if err != nil {
		if errors.Is(err, ErrBlocked) {
			if updateErr := services.UpdateUserTelegramBotEnabled(messageRequest.ChatID, false); updateErr != nil {
				logger.L().Warnw("failed to disable telegram bot for blocked user", "error", updateErr, "telegram_id", messageRequest.ChatID)
			}
			return nil, nil
		}

		return nil, err
	}

	if !response.OK {
		return nil, errors.New("telegram response not ok")
	}

	return response, nil
}

func removeMessageInlineKeyboard(chatID int64, messageID int64) error {
	return editMessageInlineKeyboard(chatID, messageID, [][]inlineKeyboardButton{})
}

func editMessageInlineKeyboard(chatID int64, messageID int64, keyboard [][]inlineKeyboardButton) error {
	request := editMessageReplyMarkupRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		ReplyMarkup: &inlineKeyboardMarkup{InlineKeyboard: keyboard},
	}

	response, err := CallAPI[editMessageReplyMarkupResponse]("editMessageReplyMarkup", request)
	if err != nil {
		return err
	}

	if !response.OK {
		return errors.New("telegram editMessageReplyMarkup response not ok")
	}

	return nil
}

func editMessageInlineKeyboardTolerant(chatID int64, messageID int64, keyboard [][]inlineKeyboardButton) error {
	err := editMessageInlineKeyboard(chatID, messageID, keyboard)
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}

	return err
}
