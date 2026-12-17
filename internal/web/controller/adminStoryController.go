package controller

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/ScotlynTurner/space-adventure/internal/store"
	"github.com/ScotlynTurner/space-adventure/internal/storyurl"
)

func (c *StoryController) isAdmin(r *http.Request) (bool, error) {
	userID, loggedIn := c.sessions.UserID(r)
	if !loggedIn {
		return false, nil
	}
	return c.auth.IsAdmin(r.Context(), userID)
}

func (c *StoryController) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "private, no-store")
	admin, err := c.isAdmin(r)
	if err != nil {
		log.Printf("check story editor access: %v", err)
		http.Error(w, "Could not verify admin access", http.StatusInternalServerError)
		return false
	}
	if !admin {
		http.Error(w, "Admin access required", http.StatusForbidden)
	}
	return admin
}

func (c *StoryController) AdminHome(w http.ResponseWriter, r *http.Request) {
	if c.requireAdmin(w, r) {
		http.Redirect(w, r, "/admin/story/"+storyurl.Reference(1), http.StatusSeeOther)
	}
}

func (c *StoryController) ShowAdminStory(w http.ResponseWriter, r *http.Request) {
	if c.requireAdmin(w, r) {
		c.showStory(w, r, true, "/admin/story/")
	}
}

func (c *StoryController) AddOption(w http.ResponseWriter, r *http.Request) {
	if !c.requireAdmin(w, r) {
		return
	}
	storyID, err := parseURLID(r.PathValue("ref"))
	if err != nil {
		http.Error(w, "Invalid story ID", http.StatusBadRequest)
		return
	}
	if !parseAdminForm(w, r) {
		return
	}
	text := r.PostForm.Get("option")
	if strings.TrimSpace(text) == "" {
		http.Error(w, "Option text is required", http.StatusBadRequest)
		return
	}
	nextID, nextErr := optionalAdminID(r.PostForm.Get("next"))
	endingID, endingErr := optionalAdminID(r.PostForm.Get("ending"))
	if nextErr != nil || endingErr != nil || (nextID > 0 && endingID > 0) {
		http.Error(w, "Enter one valid destination ID or leave both fields blank", http.StatusBadRequest)
		return
	}
	option := store.Option{Opt: text, NextNodeID: nextID, EndingID: endingID}
	if err := c.stories.AddOptionToStory(r.Context(), storyID, option); err != nil {
		writeStoryEditError(w, err)
		return
	}
	http.Redirect(w, r, "/admin/story/"+storyurl.Reference(storyID), http.StatusSeeOther)
}

func (c *StoryController) AddLinkedStory(w http.ResponseWriter, r *http.Request) {
	if !c.requireAdmin(w, r) {
		return
	}
	if !parseAdminForm(w, r) {
		return
	}
	storyID, storyErr := parseURLID(r.PathValue("ref"))
	optionID, optionErr := parseID(r.PostForm.Get("optionID"))
	if storyErr != nil || optionErr != nil {
		http.Error(w, "Invalid story or option ID", http.StatusBadRequest)
		return
	}
	description := r.PostForm.Get("description")
	if strings.TrimSpace(description) == "" {
		http.Error(w, "Story description is required", http.StatusBadRequest)
		return
	}
	story := store.StoryNode{Description: description, Image: strings.TrimSpace(r.PostForm.Get("image"))}
	newStoryID, err := c.stories.AddStoryToOption(r.Context(), storyID, optionID, story)
	if err != nil {
		writeStoryEditError(w, err)
		return
	}
	http.Redirect(w, r, "/admin/story/"+storyurl.Reference(newStoryID), http.StatusSeeOther)
}

func parseAdminForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return false
	}
	return true
}

func optionalAdminID(raw string) (int16, error) {
	if raw == "" {
		return 0, nil
	}
	return parseID(raw)
}

func writeStoryEditError(w http.ResponseWriter, err error) {
	log.Printf("save story edit: %v", err)
	switch {
	case errors.Is(err, store.ErrOptionAlreadyLinked):
		http.Error(w, "This option already leads to a story. Reload the page to see it.", http.StatusConflict)
		return
	case errors.Is(err, store.ErrRecordNotFound):
		http.Error(w, "This option does not belong to the story", http.StatusNotFound)
		return
	}
	var apiErr *store.PostgRESTError
	if errors.As(err, &apiErr) && apiErr.Code == "23503" {
		http.Error(w, "The story or destination no longer exists", http.StatusBadRequest)
		return
	}
	http.Error(w, "Could not save the story edit", http.StatusInternalServerError)
}
