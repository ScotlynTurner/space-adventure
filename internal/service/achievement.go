package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ScotlynTurner/space-adventure/internal/store"
)

// AchievementStore is the persistence contract used for ending unlocks.
type AchievementStore interface {
	GetEnding(ctx context.Context, id int16) (store.EndingNode, error)
	HasUserAchievement(ctx context.Context, userID, achievementID int8) (bool, error)
	AddUserAchievement(ctx context.Context, record store.UserAchievement) error
	GetUserAchievements(ctx context.Context, userID int8) ([]store.Achievement, error)
}

// AchievementService records achievements discovered by the current user.
type AchievementService struct {
	store AchievementStore
}

func NewAchievementService(achievementStore AchievementStore) *AchievementService {
	return &AchievementService{store: achievementStore}
}

// GetUserAchievements returns the achievements unlocked by one user.
func (s *AchievementService) GetUserAchievements(ctx context.Context, userID int8) ([]store.Achievement, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("user ID must be positive")
	}
	return s.store.GetUserAchievements(ctx, userID)
}

// RecordEnding adds the ending's achievement once for the given user.
// It returns the ending and whether a new user-achievement row was created.
func (s *AchievementService) RecordEnding(ctx context.Context, userID int8, endingID int16) (store.EndingNode, bool, error) {
	if userID <= 0 {
		return store.EndingNode{}, false, fmt.Errorf("user ID must be positive")
	}
	if endingID <= 0 {
		return store.EndingNode{}, false, fmt.Errorf("ending ID must be positive")
	}

	ending, err := s.store.GetEnding(ctx, endingID)
	if errors.Is(err, store.ErrRecordNotFound) {
		return store.EndingNode{}, false, fmt.Errorf("%w: %d", ErrEndingNotFound, endingID)
	}
	if err != nil {
		return store.EndingNode{}, false, err
	}
	if ending.AchievementID <= 0 {
		return ending, false, nil
	}

	exists, err := s.store.HasUserAchievement(ctx, userID, ending.AchievementID)
	if err != nil {
		return store.EndingNode{}, false, err
	}
	if exists {
		return ending, false, nil
	}

	record := store.UserAchievement{
		UserID:        userID,
		AchievementID: ending.AchievementID,
		UnlockedAt:    time.Now().UTC(),
	}
	if err := s.store.AddUserAchievement(ctx, record); err != nil {
		return store.EndingNode{}, false, err
	}
	return ending, true, nil
}
