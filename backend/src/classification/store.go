package classification

import (
	"context"
	"errors"
	"termorize/src/enums"
	"termorize/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Store interface {
	WithClaim(context.Context, uuid.UUID, func(Store) error) error
	Load(context.Context, uuid.UUID) (*models.Word, error)
	Save(context.Context, models.Word, enums.PartOfSpeech) error
	Pending(context.Context, uuid.UUID, int) ([]uuid.UUID, error)
}

type WordStore struct{ DB *gorm.DB }

func (s WordStore) WithClaim(ctx context.Context, id uuid.UUID, run func(Store) error) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Coordinate API and cron workers without locking out manual edits.
		var claimed bool
		if err := tx.Raw("SELECT pg_try_advisory_xact_lock(hashtextextended(?, 0))", "classification:"+id.String()).Scan(&claimed).Error; err != nil {
			return err
		}
		if !claimed {
			return nil
		}
		return run(WordStore{DB: tx})
	})
}

func (s WordStore) Load(ctx context.Context, id uuid.UUID) (*models.Word, error) {
	var word models.Word
	err := s.DB.WithContext(ctx).First(&word, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &word, err
}

func (s WordStore) Save(ctx context.Context, word models.Word, category enums.PartOfSpeech) error {
	return s.DB.WithContext(ctx).Model(&models.Word{}).
		Where("id = ? AND part_of_speech IS NULL AND word = ? AND language = ?", word.ID, word.Word, word.Language).
		Update("part_of_speech", category).Error
}

func (s WordStore) ResetUnknown(ctx context.Context) error {
	return s.DB.WithContext(ctx).Model(&models.Word{}).
		Where("part_of_speech = ?", enums.PartOfSpeechUnknown).
		Update("part_of_speech", nil).Error
}

func (s WordStore) Pending(ctx context.Context, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, limit)
	err := s.DB.WithContext(ctx).Model(&models.Word{}).
		Where("part_of_speech IS NULL AND id > ?", after).Order("id").Limit(limit).Pluck("id", &ids).Error
	return ids, err
}
