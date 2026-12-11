package main

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// appConfig holds settings supplied through the environment.
type appConfig struct {
	Address               string
	SupabaseURL           string
	SupabaseKey           string
	SupabaseStorageBucket string
	SessionSecret         string
}

func loadConfig() appConfig {
	loadProjectDotEnv()

	address := os.Getenv("PORT")
	if address == "" {
		address = ":8080"
	}
	supabaseURL := os.Getenv("SUPABASE_URL")
	if supabaseURL == "" {
		log.Fatal("SUPABASE_URL environment variable not set")
	}
	supabaseKey := os.Getenv("SUPABASE_SECRET_KEY")
	if supabaseKey == "" {
		log.Fatal("SUPABASE_SECRET_KEY environment variable not set")
	}
	storageBucket := os.Getenv("SUPABASE_STORAGE_BUCKET")
	if storageBucket == "" {
		storageBucket = "game-media"
	}
	sessionSecret := os.Getenv("SESSION_SECRET")
	return appConfig{
		Address:               address,
		SupabaseURL:           supabaseURL,
		SupabaseKey:           supabaseKey,
		SupabaseStorageBucket: storageBucket,
		SessionSecret:         sessionSecret,
	}
}

func loadProjectDotEnv() {
	workingDir, err := os.Getwd()
	if err != nil {
		loadDotEnv(".env")
		return
	}
	for dir := workingDir; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			loadDotEnv(filepath.Join(dir, ".env"))
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			loadDotEnv(filepath.Join(workingDir, ".env"))
			return
		}
	}
}

// loadDotEnv loads KEY=value entries without replacing values already supplied
// by the process environment. A missing .env file is fine for deployed runs.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			log.Printf("load .env setting %s: %v", key, err)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("read .env: %v", err)
	}
}
