package controllers

import (
	"errors"
	nethttp "net/http"
	"strconv"
	"strings"
	"termorize/src/services"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

func GetExerciseStatistics(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	statistics, err := services.GetExerciseStatistics(userID)
	if err != nil {
		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, statistics)
}

func GetExercises(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	page := 1
	pageSize := 50

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			pageSize = parsed
		}
	}

	response, err := services.GetExercises(userID, page, pageSize)
	if err != nil {
		if services.InvalidPaginationError(err) {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, response)
}

func RandomExercise(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	excludeAudio := c.Query("exclude_audio") == "true"
	var body struct {
		ExcludeAudio bool `json:"exclude_audio"`
	}
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		excludeAudio = excludeAudio || body.ExcludeAudio
	}

	var result *services.RandomExerciseResult
	var err error
	if excludeAudio {
		result, err = services.CreateRandomExerciseExcludingAudio(userID)
	} else {
		result, err = services.CreateRandomExercise(userID)
	}
	if err != nil {
		if errors.Is(err, services.ErrNoExerciseTypeAvailable) {
			c.JSON(nethttp.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, services.ErrNoVocabularyForExercise) {
			c.JSON(nethttp.StatusUnprocessableEntity, gin.H{"error": services.ErrNoVocabularyForExercise.Error()})
			return
		}

		if errors.Is(err, services.ErrAllVocabularyMastered) {
			c.JSON(nethttp.StatusUnprocessableEntity, gin.H{"error": services.ErrAllVocabularyMastered.Error()})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, gin.H{
		"exercise_id":                     result.ExerciseID,
		"type":                            result.Type,
		"question_word":                   result.QuestionWord,
		"language":                        result.Language,
		"answer_language":                 result.AnswerLanguage,
		"question_word_id":                result.QuestionWordID,
		"audio_word_id":                   result.AudioWordID,
		"options":                         result.Options,
		"cards":                           result.Cards,
		"description":                     result.Description,
		"show_ignore_language_suggestion": result.ShowIgnoreLanguageSuggestion,
	})
}

func VerifyExercise(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	exerciseIDStr := c.Param("id")
	exerciseID, err := uuid.Parse(exerciseIDStr)
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid exercise id"})
		return
	}

	var body struct {
		Answer string `json:"answer" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "answer is required"})
		return
	}

	result, err := services.VerifyExerciseAnswer(exerciseID, userID, body.Answer)
	if err != nil {
		if errors.Is(err, services.ErrExerciseNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}

		if errors.Is(err, services.ErrExerciseNotInProgress) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": "exercise is not in progress"})
			return
		}

		if errors.Is(err, services.ErrExerciseVocabularyDeleted) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseVocabularyDeleted.Error()})
			return
		}

		if errors.Is(err, services.ErrInvalidGapAnswer) {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if errors.Is(err, services.ErrInvalidMatchPairResults) {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": services.ErrInvalidMatchPairResults.Error()})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, gin.H{
		"result":               result.Result,
		"correct_answer":       result.CorrectAnswer,
		"description_feedback": result.DescriptionFeedback,
		"gap_feedback":         result.GapFeedback,
		"knowledge":            result.Knowledge,
		"progress_delta":       result.ProgressDelta,
	})
}

func IgnoreExercise(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	exerciseIDStr := c.Param("id")
	exerciseID, err := uuid.Parse(exerciseIDStr)
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid exercise id"})
		return
	}

	if err := services.IgnoreUserExercise(exerciseID, userID); err != nil {
		if errors.Is(err, services.ErrExerciseNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}

		if errors.Is(err, services.ErrExerciseNotInProgress) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": "exercise is not in progress"})
			return
		}

		if errors.Is(err, services.ErrExerciseVocabularyDeleted) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseVocabularyDeleted.Error()})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, gin.H{"status": "ignored"})
}

func IgnoreAudioLanguage(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	exerciseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid exercise id"})
		return
	}

	user, err := services.IgnoreAudioLanguageForExercise(exerciseID, userID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrExerciseNotFound):
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "exercise not found"})
		case errors.Is(err, services.ErrExerciseNotAudio):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseNotAudio.Error()})
		case errors.Is(err, services.ErrExerciseNotInProgress):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseNotInProgress.Error()})
		case errors.Is(err, services.ErrExerciseVocabularyDeleted):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseVocabularyDeleted.Error()})
		default:
			ServerError(c, err)
		}
		return
	}

	c.JSON(nethttp.StatusOK, user)
}

func IgnoreDescriptionLanguage(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	exerciseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid exercise id"})
		return
	}

	user, err := services.IgnoreDescriptionLanguageForExercise(exerciseID, userID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrExerciseNotFound):
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "exercise not found"})
		case errors.Is(err, services.ErrExerciseNotDescription):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseNotDescription.Error()})
		case errors.Is(err, services.ErrExerciseNotInProgress):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseNotInProgress.Error()})
		case errors.Is(err, services.ErrExerciseVocabularyDeleted):
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseVocabularyDeleted.Error()})
		default:
			ServerError(c, err)
		}
		return
	}

	c.JSON(nethttp.StatusOK, user)
}

func CompleteMatchPairsExercise(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	exerciseIDStr := c.Param("id")
	exerciseID, err := uuid.Parse(exerciseIDStr)
	if err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid exercise id"})
		return
	}

	var body struct {
		Attempts []struct {
			FirstCardID  string `json:"first_card_id" binding:"required"`
			SecondCardID string `json:"second_card_id" binding:"required"`
		} `json:"attempts" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "attempts are required"})
		return
	}

	attempts := make([]services.MatchPairAttempt, 0, len(body.Attempts))
	for _, item := range body.Attempts {
		attempts = append(attempts, services.MatchPairAttempt{
			FirstCardID:  item.FirstCardID,
			SecondCardID: item.SecondCardID,
		})
	}

	result, err := services.CompleteMatchPairsExercise(exerciseID, userID, attempts)
	if err != nil {
		if errors.Is(err, services.ErrExerciseNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}

		if errors.Is(err, services.ErrExerciseNotInProgress) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": "exercise is not in progress"})
			return
		}

		if errors.Is(err, services.ErrExerciseVocabularyDeleted) {
			c.JSON(nethttp.StatusConflict, gin.H{"error": services.ErrExerciseVocabularyDeleted.Error()})
			return
		}

		if errors.Is(err, services.ErrInvalidMatchPairResults) {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": services.ErrInvalidMatchPairResults.Error()})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, result)
}

func GetExercisesByIDs(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	idsParam := c.Query("ids")
	if idsParam == "" {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "ids parameter is required"})
		return
	}

	rawIDs := strings.Split(idsParam, ",")
	ids := make([]uuid.UUID, 0, len(rawIDs))

	for _, raw := range rawIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid id: " + raw})
			return
		}

		ids = append(ids, id)
	}

	exercises, err := services.GetExercisesByIDs(userID, ids)
	if err != nil {
		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, exercises)
}
