package services

import (
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMatchSelectionReassignsSharedTranslation(t *testing.T) {
	var rows []exerciseMatchPairCandidate
	for _, pair := range [][2]string{{"A", "a"}, {"C", "d"}, {"C", "c"}, {"D", "d"}, {"B", "b"}, {"E", "e"}} {
		rows = append(rows, exerciseMatchPairCandidate{VocabularyID: uuid.New(), OriginalWord: pair[0], TranslationWord: pair[1]})
	}
	options := selectMatchPairs(rows, rows[0].VocabularyID)
	require.Len(t, options, matchPairsVocabularyCount)
	require.Equal(t, rows[0].VocabularyID, options[0].VocabularyID)
	for _, option := range options {
		require.NotEqual(t, rows[1].VocabularyID, option.VocabularyID)
	}
}
