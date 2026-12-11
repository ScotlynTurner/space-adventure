package main

import (
	"log"
	"net/http"

	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/store"
	"github.com/ScotlynTurner/space-adventure/internal/web"
)

func main() {
	config := loadConfig()

	supabase, err := store.NewSupabaseStoreWithBucket(config.SupabaseURL, config.SupabaseKey, config.SupabaseStorageBucket)
	if err != nil {
		log.Fatal(err)
	}
	sessionSecret := config.SessionSecret
	if sessionSecret == "" {
		sessionSecret = config.SupabaseKey
	}
	sessions, err := session.NewManager(sessionSecret)
	if err != nil {
		log.Fatal(err)
	}

	serverDeps := web.ServerDeps{
		StoryStore:       supabase,
		AchievementStore: supabase,
		AuthStore:        supabase,
		Sessions:         sessions,
	}

	handler := web.NewServer(serverDeps)

	log.Printf("Space Adventure listening on %s", config.Address)
	log.Fatal(http.ListenAndServe(config.Address, handler))
}
