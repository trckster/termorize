package http

import (
	"net/http"
	"termorize/src/controllers"
	"termorize/src/http/middlewares"
	"termorize/src/integrations/telegram"

	"github.com/gin-gonic/gin"
)

func defineProtectedRoutes(group *gin.RouterGroup) {
	group.GET("/admin/ai/settings", controllers.GetAdminAISettings)
	group.GET("/admin/ai/models", controllers.GetAdminAIModels)
	group.PUT("/admin/ai/settings/:useCase", controllers.SaveAdminAISetting)
	group.DELETE("/admin/ai/settings/:useCase", controllers.ResetAdminAISetting)
	group.POST("/admin/ai/test/:useCase", controllers.TestAdminAIUseCase)
	group.GET("/admin/categorization/unknown", controllers.GetAdminUnknownWords)
	group.GET("/admin/categorization/mismatches", controllers.GetAdminMismatchedVocabulary)
	group.GET("/admin/categorization/words", controllers.GetAdminCategoryWords)
	group.GET("/admin/categorization/stats", controllers.GetAdminCategorizationStats)
	group.POST("/admin/categorization/restart", controllers.RestartAdminCategorization)
	group.PUT("/admin/words/:id/part-of-speech", controllers.SetAdminWordPartOfSpeech)
	group.GET("/me", controllers.Me)
	group.PUT("/push-subscriptions", controllers.SubscribePush)
	group.DELETE("/push-subscriptions", controllers.UnsubscribePush)
	group.POST("/push-subscriptions/status", controllers.PushStatus)
	group.POST("/push-subscriptions/test", controllers.TestPush)
	group.GET("/daily-idiom", controllers.GetDailyIdiom)
	group.GET("/daily-idiom/:id/description", controllers.GetDailyIdiomDescription)
	group.POST("/daily-idiom/:id/translate", controllers.TranslateDailyIdiom)
	group.PUT("/settings", controllers.UpdateSettings)
	group.PATCH("/settings/translation-target-language", controllers.UpdateTranslationTargetLanguage)
	group.DELETE("/settings/ignored-audio-languages/:language", controllers.RemoveIgnoredAudioLanguage)
	group.DELETE("/settings/ignored-description-languages/:language", controllers.RemoveIgnoredDescriptionLanguage)
	group.GET("/admin/dictionaries", controllers.GetAdminDictionaries)
	group.GET("/admin/dictionaries/:id/imports", controllers.GetAdminDictionaryImports)
	group.POST("/admin/dictionaries/:id/imports", controllers.StartAdminDictionaryImport)
	group.GET("/admin/users", controllers.GetAdminUsers)
	group.GET("/admin/description-models", controllers.GetAdminDescriptionModels)
	group.GET("/admin/word-descriptions", controllers.GetAdminWordDescriptions)
	group.POST("/admin/word-descriptions/:id/preview", controllers.PreviewAdminWordDescription)
	group.POST("/admin/word-descriptions/:id/approve", controllers.ApproveAdminWordDescription)
	group.GET("/admin/word-pronunciations", controllers.GetAdminWordPronunciations)
	group.GET("/admin/word-pronunciations/:id/audio", controllers.GetAdminWordPronunciationAudio)
	group.DELETE("/admin/word-pronunciations/:id", controllers.RegenerateAdminWordPronunciation)

	group.POST("/vocabulary-shares/:token/save", controllers.SaveSharedVocabulary)
	group.GET("/vocabulary", controllers.GetVocabulary)
	group.POST("/vocabulary", controllers.CreateVocabulary)
	group.POST("/vocabulary/:id/share", controllers.ShareVocabulary)
	group.DELETE("/vocabulary/:id/share", controllers.StopSharingVocabulary)
	group.POST("/vocabulary/translation", controllers.CreateVocabularyByTranslation)
	group.DELETE("/vocabulary/:id", controllers.DeleteVocabulary)
	group.GET("/exercises", controllers.GetExercises)
	group.GET("/exercises/by-ids", controllers.GetExercisesByIDs)
	group.GET("/exercises/statistics", controllers.GetExerciseStatistics)
	group.POST("/exercises/random", controllers.RandomExercise)
	group.POST("/exercises/:id/verify", controllers.VerifyExercise)
	group.POST("/exercises/:id/ignore", controllers.IgnoreExercise)
	group.POST("/exercises/:id/ignore-audio-language", controllers.IgnoreAudioLanguage)
	group.POST("/exercises/:id/ignore-description-language", controllers.IgnoreDescriptionLanguage)
	group.POST("/exercises/:id/match-pairs/complete", controllers.CompleteMatchPairsExercise)

	group.GET("/collections", controllers.GetCollections)
	group.POST("/collections", controllers.CreateCollection)
	group.GET("/collections/:id", controllers.GetCollection)
	group.PUT("/collections/:id", controllers.UpdateCollection)
	group.DELETE("/collections/:id", controllers.DeleteCollection)
	group.POST("/collections/:id/translations", controllers.AddCollectionTranslation)
	group.DELETE("/collections/:id/translations/:translationId", controllers.RemoveCollectionTranslation)
	group.PUT("/collections/:id/translations/order", controllers.ReorderCollectionTranslations)
	group.POST("/collections/:id/add-to-vocabulary", controllers.AddCollectionToVocabulary)
	group.POST("/collections/:id/practice", controllers.StartCollectionPractice)
	group.POST("/collections/:id/practice/exercises", controllers.CreateCollectionPracticeExercise)
	group.POST("/collections/:id/publish", controllers.PublishCollection)
	group.POST("/collection-generate", controllers.GenerateCollection)
	group.POST("/collection-invites/:identifier", controllers.JoinCollection)

	group.POST("/translate", controllers.Translate)
	group.POST("/translate/selection", controllers.TranslateSelection)
}

func definePublicRoutes(group *gin.RouterGroup) {
	group.POST("/pwa-installs", controllers.RecordPwaInstall)
	group.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "nice"})
	})

	group.POST("/telegram/login/start", controllers.StartTelegramLogin)
	group.POST("/telegram/login/callback", controllers.CompleteTelegramLogin)
	group.POST("/guest/login", controllers.GuestLogin)
	group.POST("/logout", controllers.Logout)

	group.GET("/settings", controllers.GetSettings)
	group.GET("/words/:id/pronunciation", controllers.GetWordPronunciation)
	group.GET("/public/vocabulary/:token", controllers.GetPublicVocabularyShare)
	group.GET("/public/collections/:id", controllers.GetPublicCollection)
	group.GET("/public/collection-invites/:identifier", controllers.GetPublicCollectionByShareIdentifier)
	group.GET("/public/collection-share-metadata", controllers.GetCollectionShareMetadata)

	group.POST("/telegram/webhook", middlewares.TelegramWebhookMiddleware(), telegram.HandleWebhook)
}
