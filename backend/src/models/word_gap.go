package models

import (
	"strings"
	"termorize/src/enums"
	"time"

	"github.com/google/uuid"
)

type WordGap struct {
	WordID            uuid.UUID `gorm:"primaryKey"`
	TranslationWordID uuid.UUID `gorm:"primaryKey"`
	Model             string
	Sentence          string   `gorm:"primaryKey"`
	Distractors       []string `gorm:"serializer:json"`
	CreatedAt         time.Time
}

const GapMarker = "___"

type GapState struct {
	Answer   string         `json:"answer"`
	Language enums.Language `json:"language"`
	Sentence string         `json:"sentence"`
	Options  []string       `json:"options"`
}

func (g GapState) CompletedSentence() string {
	return strings.Replace(g.Sentence, GapMarker, g.Answer, 1)
}
