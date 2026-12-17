package web

import (
	"net/http"

	"github.com/ScotlynTurner/space-adventure/internal/service"
	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/web/controller"
)

type Server struct {
	mux             *http.ServeMux
	menuController  *controller.MenuController
	storyController *controller.StoryController
	authController  *controller.AuthController
}

type ServerDeps struct {
	StoryStore       service.StoryStore
	AchievementStore service.AchievementStore
	AuthStore        service.AuthStore
	Sessions         *session.Manager
}

// NewServer builds the HTTP routes and serves the app's static assets.
func NewServer(deps ServerDeps) *Server {
	mux := http.NewServeMux()

	storyService := service.NewStoryService(deps.StoryStore)
	achievementService := service.NewAchievementService(deps.AchievementStore)
	authService := service.NewAuthService(deps.AuthStore)
	menuController := controller.NewMenuController(deps.Sessions, achievementService)
	storyController := controller.NewStoryController(storyService, achievementService, authService, deps.Sessions)
	authController := controller.NewAuthController(authService, deps.Sessions)

	server := &Server{
		mux:             mux,
		menuController:  menuController,
		storyController: storyController,
		authController:  authController,
	}
	server.registerRoutes()

	return server
}
