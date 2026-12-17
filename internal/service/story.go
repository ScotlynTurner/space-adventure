package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ScotlynTurner/space-adventure/internal/store"
)

var (
	ErrStoryNotFound      = errors.New("story not found")
	ErrEndingNotFound     = errors.New("ending not found")
	ErrOptionNotAvailable = errors.New("option is not available for this story")
)

// StoryStore is the persistence contract used by StoryService.
type StoryStore interface {
	GetStory(ctx context.Context, id int16) (store.StoryNode, error)
	GetEnding(ctx context.Context, id int16) (store.EndingNode, error)
	GetOptionsForStory(ctx context.Context, storyID int16) ([]store.Option, error)
	AddOptionToStory(ctx context.Context, storyID int16, option store.Option) error
	AddStoryToOption(ctx context.Context, storyID, optionID int16, story store.StoryNode) (int16, error)
	AddStory(ctx context.Context, story store.StoryNode) error
	UpdateStory(ctx context.Context, story store.StoryNode) error
	DeleteStory(ctx context.Context, id int16) error
}

// StoryWithOptions is the story data needed to render a story page.
type StoryWithOptions struct {
	Story   store.StoryNode
	Options []store.Option
}

// StoryTransition identifies the next page for a selected option.
type StoryTransition struct {
	NextStoryID int16
	EndingID    int16
}

// StoryService applies story rules and coordinates persistence.
type StoryService struct {
	stories StoryStore
}

func NewStoryService(stories StoryStore) *StoryService {
	return &StoryService{stories: stories}
}

// GetStory validates the requested ID and returns the matching story node.
func (s *StoryService) GetStory(ctx context.Context, id int16) (store.StoryNode, error) {
	if err := validateStoryID(id); err != nil {
		return store.StoryNode{}, err
	}
	story, err := s.stories.GetStory(ctx, id)
	if errors.Is(err, store.ErrRecordNotFound) {
		return store.StoryNode{}, fmt.Errorf("%w: %d", ErrStoryNotFound, id)
	}
	if err != nil {
		return store.StoryNode{}, err
	}
	return story, nil
}

// GetEnding validates the ID and returns the matching ending node.
func (s *StoryService) GetEnding(ctx context.Context, id int16) (store.EndingNode, error) {
	if id <= 0 {
		return store.EndingNode{}, fmt.Errorf("ending ID must be positive")
	}
	ending, err := s.stories.GetEnding(ctx, id)
	if errors.Is(err, store.ErrRecordNotFound) {
		return store.EndingNode{}, fmt.Errorf("%w: %d", ErrEndingNotFound, id)
	}
	if err != nil {
		return store.EndingNode{}, err
	}
	return ending, nil
}

// GetStoryWithOptions loads a story and collects the options linked to it.
func (s *StoryService) GetStoryWithOptions(ctx context.Context, id int16) (StoryWithOptions, error) {
	story, err := s.GetStory(ctx, id)
	if err != nil {
		return StoryWithOptions{}, err
	}
	options, err := s.stories.GetOptionsForStory(ctx, id)
	if err != nil {
		return StoryWithOptions{}, err
	}
	if options == nil {
		options = []store.Option{}
	}
	return StoryWithOptions{Story: story, Options: options}, nil
}

// SelectOption verifies the option belongs to this story and resolves its destination.
func (s *StoryService) SelectOption(ctx context.Context, storyID, optionID int16) (StoryTransition, error) {
	if err := validateStoryID(storyID); err != nil {
		return StoryTransition{}, err
	}
	if optionID <= 0 {
		return StoryTransition{}, fmt.Errorf("option ID must be positive")
	}
	if _, err := s.GetStory(ctx, storyID); err != nil {
		return StoryTransition{}, err
	}
	options, err := s.stories.GetOptionsForStory(ctx, storyID)
	if err != nil {
		return StoryTransition{}, err
	}
	for _, option := range options {
		if option.ID != optionID {
			continue
		}
		if option.NextNodeID > 0 {
			return StoryTransition{NextStoryID: option.NextNodeID}, nil
		}
		endingID := option.EndingID
		if endingID <= 0 {
			endingID = 1
		}
		if _, err := s.GetEnding(ctx, endingID); err != nil {
			return StoryTransition{}, err
		}
		return StoryTransition{EndingID: endingID}, nil
	}
	return StoryTransition{}, fmt.Errorf("%w: story %d, option %d", ErrOptionNotAvailable, storyID, optionID)
}

func (s *StoryService) AddOptionToStory(ctx context.Context, storyID int16, option store.Option) error {
	return s.stories.AddOptionToStory(ctx, storyID, option)
}

func (s *StoryService) AddStoryToOption(ctx context.Context, storyID, optionID int16, story store.StoryNode) (int16, error) {
	return s.stories.AddStoryToOption(ctx, storyID, optionID, story)
}

func (s *StoryService) AddStory(ctx context.Context, story store.StoryNode) error {
	if err := validateStoryID(story.ID); err != nil {
		return err
	}
	return s.stories.AddStory(ctx, story)
}

func (s *StoryService) UpdateStory(ctx context.Context, story store.StoryNode) error {
	if err := validateStoryID(story.ID); err != nil {
		return err
	}
	return s.stories.UpdateStory(ctx, story)
}

func (s *StoryService) DeleteStory(ctx context.Context, id int16) error {
	if err := validateStoryID(id); err != nil {
		return err
	}
	return s.stories.DeleteStory(ctx, id)
}

func validateStoryID(id int16) error {
	if id <= 0 {
		return fmt.Errorf("story ID must be positive")
	}
	return nil
}
