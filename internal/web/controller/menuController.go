package controller

import (
	"bytes"
	"log"
	"net/http"

	"github.com/ScotlynTurner/space-adventure/internal/service"
	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/store"
	"github.com/ScotlynTurner/space-adventure/internal/view"
)

type MenuController struct {
	sessions     *session.Manager
	achievements *service.AchievementService
}

func NewMenuController(sessions *session.Manager, achievements *service.AchievementService) *MenuController {
	return &MenuController{sessions: sessions, achievements: achievements}
}

func (c *MenuController) LoadHome(w http.ResponseWriter, r *http.Request) {
	_, loggedIn := c.sessions.UserID(r)
	data := struct {
		Title    string
		LoggedIn bool
	}{
		Title:    "SpaceAdventure",
		LoggedIn: loggedIn,
	}

	var body bytes.Buffer
	if err := view.RenderTemplate(&body, "menu.tmpl", data); err != nil {
		log.Printf("render home page: %v", err)
		http.Error(w, "Could not load home page", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
}

func (c *MenuController) LoadAchievements(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := c.sessions.UserID(r)
	data := struct {
		Title        string
		LoggedIn     bool
		Achievements []store.Achievement
	}{
		Title:    "Achievements",
		LoggedIn: loggedIn,
	}
	if loggedIn {
		achievements, err := c.achievements.GetUserAchievements(r.Context(), userID)
		if err != nil {
			log.Printf("load achievements for user %d: %v", userID, err)
			http.Error(w, "Could not load achievements", http.StatusInternalServerError)
			return
		}
		data.Achievements = achievements
	}

	var body bytes.Buffer
	if err := view.RenderTemplate(&body, "achievements.tmpl", data); err != nil {
		log.Printf("render achievements page: %v", err)
		http.Error(w, "Could not load achievements", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
}
