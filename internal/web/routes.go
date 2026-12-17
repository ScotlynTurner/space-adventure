package web

import "net/http"

func (s *Server) registerRoutes() {
	s.mux.Handle("GET /styles/",
		http.StripPrefix("/styles/", http.FileServer(http.Dir("internal/view/styles"))))
	s.mux.Handle("GET /scripts/",
		http.StripPrefix("/scripts/", http.FileServer(http.Dir("internal/view/scripts"))))
	s.mux.Handle("GET /static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("internal/view/static"))))

	s.mux.HandleFunc("GET /{$}", s.menuController.LoadHome)
	s.mux.HandleFunc("GET /achievements", s.menuController.LoadAchievements)
	s.mux.HandleFunc("GET /login", s.authController.LoginPage)
	s.mux.HandleFunc("POST /login", s.authController.Login)
	s.mux.HandleFunc("GET /register", s.authController.RegisterPage)
	s.mux.HandleFunc("POST /register", s.authController.Register)
	s.mux.HandleFunc("POST /logout", s.authController.Logout)
	s.mux.HandleFunc("GET /story", s.storyController.BeginStory)
	s.mux.HandleFunc("GET /story/{ref}", s.storyController.ShowStory)
	s.mux.HandleFunc("POST /story/{ref}", s.storyController.SubmitOption)
	s.mux.HandleFunc("GET /ending/{ref}", s.storyController.ShowEnding)

	adminPosts := http.NewCrossOriginProtection()
	s.mux.HandleFunc("GET /admin", s.storyController.AdminHome)
	s.mux.HandleFunc("GET /admin/story/{ref}", s.storyController.ShowAdminStory)
	s.mux.Handle("POST /admin/story/{ref}/options", adminPosts.Handler(http.HandlerFunc(s.storyController.AddOption)))
	s.mux.Handle("POST /admin/story/{ref}/options/story", adminPosts.Handler(http.HandlerFunc(s.storyController.AddLinkedStory)))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
