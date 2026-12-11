package controller

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/ScotlynTurner/space-adventure/internal/service"
	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/store"
	"github.com/ScotlynTurner/space-adventure/internal/view"
)

type StoryController struct {
	stories      *service.StoryService
	achievements *service.AchievementService
	sessions     *session.Manager
}

type storyPageData struct {
	Title    string
	Story    store.StoryNode
	Options  []store.Option
	LoggedIn bool
}

type endingPageData struct {
	Title    string
	Ending   store.EndingNode
	LoggedIn bool
}

func NewStoryController(stories *service.StoryService, achievements *service.AchievementService, sessions *session.Manager) *StoryController {
	return &StoryController{stories: stories, achievements: achievements, sessions: sessions}
}

func (c *StoryController) BeginStory(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/story/1", http.StatusFound)
}

func (c *StoryController) ShowStory(w http.ResponseWriter, r *http.Request) {
	storyID, err := parsePathID(r, "id")
	if err != nil {
		http.Error(w, "Invalid story ID", http.StatusBadRequest)
		return
	}
	content, err := c.stories.GetStoryWithOptions(r.Context(), storyID)
	if err != nil {
		if errors.Is(err, service.ErrStoryNotFound) {
			http.Error(w, "Story node was not found", http.StatusNotFound)
			return
		}
		log.Printf("load story node %d: %v", storyID, err)
		http.Error(w, "Could not load the story", http.StatusInternalServerError)
		return
	}

	pageData := storyPageData{
		Title:   "Adventure Begins",
		Story:   content.Story,
		Options: content.Options,
	}
	_, pageData.LoggedIn = c.sessions.UserID(r)

	var body bytes.Buffer
	if err := view.RenderTemplate(&body, "story.tmpl", pageData); err != nil {
		log.Printf("render story page: %v", err)
		http.Error(w, "Could not load the story", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
}

func (c *StoryController) ShowEnding(w http.ResponseWriter, r *http.Request) {
	endingID, err := parsePathID(r, "id")
	if err != nil {
		http.Error(w, "Invalid ending ID", http.StatusBadRequest)
		return
	}
	var ending store.EndingNode
	userID, loggedIn := c.sessions.UserID(r)
	if loggedIn {
		ending, _, err = c.achievements.RecordEnding(r.Context(), userID, endingID)
	} else {
		ending, err = c.stories.GetEnding(r.Context(), endingID)
	}
	if err != nil {
		if errors.Is(err, service.ErrEndingNotFound) {
			http.Error(w, "Ending was not found", http.StatusNotFound)
			return
		}
		log.Printf("load ending %d: %v", endingID, err)
		http.Error(w, "Could not load the ending", http.StatusInternalServerError)
		return
	}

	pageData := endingPageData{Title: "Ending", Ending: ending, LoggedIn: loggedIn}
	var body bytes.Buffer
	if err := view.RenderTemplate(&body, "ending.tmpl", pageData); err != nil {
		log.Printf("render ending page: %v", err)
		http.Error(w, "Could not load the ending", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
}

func (c *StoryController) SubmitOption(w http.ResponseWriter, r *http.Request) {
	storyID, err := parsePathID(r, "id")
	if err != nil {
		http.Error(w, "Invalid story ID", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}
	optionID, err := parseID(r.FormValue("optionID"))
	if err != nil {
		http.Error(w, "Select an option before submitting", http.StatusBadRequest)
		return
	}

	transition, err := c.stories.SelectOption(r.Context(), storyID, optionID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrStoryNotFound):
			http.Error(w, "Story node was not found", http.StatusNotFound)
		case errors.Is(err, service.ErrEndingNotFound):
			http.Error(w, "The selected option has no valid ending", http.StatusNotFound)
		case errors.Is(err, service.ErrOptionNotAvailable):
			http.Error(w, "That option does not belong to this story", http.StatusBadRequest)
		default:
			log.Printf("select option %d for story %d: %v", optionID, storyID, err)
			http.Error(w, "Could not continue the story", http.StatusInternalServerError)
		}
		return
	}
	if transition.NextStoryID > 0 {
		http.Redirect(w, r, "/story/"+strconv.FormatInt(int64(transition.NextStoryID), 10), http.StatusSeeOther)
		return
	}
	if transition.EndingID > 0 {
		http.Redirect(w, r, "/ending/"+strconv.FormatInt(int64(transition.EndingID), 10), http.StatusSeeOther)
		return
	}
	log.Printf("option %d for story %d had no destination", optionID, storyID)
	http.Error(w, "Could not continue the story", http.StatusInternalServerError)
}

func parsePathID(r *http.Request, name string) (int8, error) {
	return parseID(r.PathValue(name))
}

func parseID(raw string) (int8, error) {
	id, err := strconv.ParseInt(raw, 10, 8)
	if err != nil || id <= 0 {
		return 0, errors.New("ID must be a positive integer")
	}
	return int8(id), nil
}
