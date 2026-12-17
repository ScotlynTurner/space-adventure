package controller

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/ScotlynTurner/space-adventure/internal/service"
	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/view"
)

type AuthController struct {
	auth     *service.AuthService
	sessions *session.Manager
}

type authPageData struct {
	Title    string
	Username string
	Error    string
	LoggedIn bool
}

func NewAuthController(auth *service.AuthService, sessions *session.Manager) *AuthController {
	return &AuthController{auth: auth, sessions: sessions}
}

func (c *AuthController) LoginPage(w http.ResponseWriter, r *http.Request) {
	c.render(w, r, "login.tmpl", http.StatusOK, authPageData{Title: "Login"})
}

func (c *AuthController) RegisterPage(w http.ResponseWriter, r *http.Request) {
	c.render(w, r, "register.tmpl", http.StatusOK, authPageData{Title: "Register"})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	username, password, err := parseCredentials(w, r)
	if err != nil {
		c.render(w, r, "login.tmpl", http.StatusBadRequest, authPageData{
			Title: "Login", Error: "Enter your username and password.",
		})
		return
	}
	user, err := c.auth.Login(r.Context(), username, password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.render(w, r, "login.tmpl", http.StatusUnauthorized, authPageData{
			Title: "Login", Username: username, Error: "Username or password is incorrect.",
		})
		return
	}
	if err != nil {
		log.Printf("authenticate user: %v", err)
		http.Error(w, "Could not log in", http.StatusInternalServerError)
		return
	}
	c.sessions.SetUserID(w, r, user.ID)
	if user.Username == service.AdminUsername {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	username, password, err := parseCredentials(w, r)
	if err != nil {
		c.render(w, r, "register.tmpl", http.StatusBadRequest, authPageData{
			Title: "Register", Error: "Enter a username and password.",
		})
		return
	}
	user, err := c.auth.Register(r.Context(), username, password)
	if errors.Is(err, service.ErrUsernameTaken) {
		c.render(w, r, "register.tmpl", http.StatusConflict, authPageData{
			Title: "Register", Username: username, Error: "That username is already registered.",
		})
		return
	}
	if errors.Is(err, service.ErrInvalidRegistration) {
		message := strings.TrimPrefix(err.Error(), service.ErrInvalidRegistration.Error()+": ")
		c.render(w, r, "register.tmpl", http.StatusBadRequest, authPageData{
			Title: "Register", Username: username, Error: message,
		})
		return
	}
	if err != nil {
		log.Printf("register user: %v", err)
		http.Error(w, "Could not create the account", http.StatusInternalServerError)
		return
	}
	c.sessions.SetUserID(w, r, user.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	c.sessions.Clear(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func parseCredentials(w http.ResponseWriter, r *http.Request) (string, string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		return "", "", err
	}
	username := r.FormValue("username")
	password := r.FormValue("password")
	if username == "" || password == "" {
		return "", "", errors.New("username and password are required")
	}
	return username, password, nil
}

func (c *AuthController) render(w http.ResponseWriter, r *http.Request, template string, status int, data authPageData) {
	_, data.LoggedIn = c.sessions.UserID(r)
	var body bytes.Buffer
	if err := view.RenderTemplate(&body, template, data); err != nil {
		log.Printf("render auth page %s: %v", template, err)
		http.Error(w, "Could not load the page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())
}
