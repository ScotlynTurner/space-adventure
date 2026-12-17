package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ScotlynTurner/space-adventure/internal/store"
	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrUsernameTaken       = errors.New("username is already registered")
	ErrInvalidRegistration = errors.New("invalid registration")
)

const (
	AdminUsername       = "admin"
	passwordHashTime    = 2
	passwordHashMemory  = 19 * 1024
	passwordHashThreads = 1
	passwordHashLength  = 32
	passwordSaltLength  = 16
)

type AuthStore interface {
	GetUserByUsername(ctx context.Context, username string) (store.User, error)
	CreateUser(ctx context.Context, username, passwordHash string) (store.User, error)
}

type AuthService struct {
	users AuthStore
}

func NewAuthService(users AuthStore) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Register(ctx context.Context, username, password string) (store.User, error) {
	username, err := normalizeUsername(username)
	if err != nil {
		return store.User{}, fmt.Errorf("%w: %v", ErrInvalidRegistration, err)
	}
	if username == AdminUsername {
		return store.User{}, ErrUsernameTaken
	}
	if utf8.RuneCountInString(password) < 8 {
		return store.User{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidRegistration)
	}
	if len(password) > 128 {
		return store.User{}, fmt.Errorf("%w: password must be 128 bytes or fewer", ErrInvalidRegistration)
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return store.User{}, err
	}
	user, err := s.users.CreateUser(ctx, username, passwordHash)
	if errors.Is(err, store.ErrUserAlreadyExists) {
		return store.User{}, ErrUsernameTaken
	}
	if err != nil {
		return store.User{}, err
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, username, password string) (store.User, error) {
	username, err := normalizeUsername(username)
	if err != nil || password == "" || len(password) > 128 {
		return store.User{}, ErrInvalidCredentials
	}
	user, err := s.users.GetUserByUsername(ctx, username)
	if errors.Is(err, store.ErrRecordNotFound) {
		return store.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return store.User{}, err
	}
	valid := verifyPassword(password, user.PasswordHash)
	if !valid {
		return store.User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *AuthService) IsAdmin(ctx context.Context, userID int8) (bool, error) {
	admin, err := s.users.GetUserByUsername(ctx, AdminUsername)
	if errors.Is(err, store.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil && admin.ID == userID && admin.Username == AdminUsername, err
}

func normalizeUsername(username string) (string, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	length := utf8.RuneCountInString(username)
	if length < 3 || length > 32 {
		return "", fmt.Errorf("username must be between 3 and 32 characters")
	}
	for _, character := range username {
		if !unicode.IsLetter(character) && !unicode.IsDigit(character) && !strings.ContainsRune("._-", character) {
			return "", fmt.Errorf("username may contain letters, numbers, periods, underscores, and hyphens")
		}
	}
	return username, nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, passwordSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	derivedKey := argon2.IDKey([]byte(password), salt, passwordHashTime, passwordHashMemory, passwordHashThreads, passwordHashLength)
	return fmt.Sprintf("argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		passwordHashMemory,
		passwordHashTime,
		passwordHashThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(derivedKey)), nil
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "argon2id" || parts[1] != "v=19" {
		return false
	}
	var memory, iterations, threads uint32
	for _, item := range strings.Split(parts[2], ",") {
		keyValue := strings.SplitN(item, "=", 2)
		if len(keyValue) != 2 {
			return false
		}
		value, err := strconv.ParseUint(keyValue[1], 10, 32)
		if err != nil {
			return false
		}
		switch keyValue[0] {
		case "m":
			memory = uint32(value)
		case "t":
			iterations = uint32(value)
		case "p":
			threads = uint32(value)
		default:
			return false
		}
	}
	if memory < 8*1024 || memory > 64*1024 || iterations == 0 || iterations > 5 || threads == 0 || threads > 4 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(salt) < passwordSaltLength || len(salt) > 64 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(expected) != passwordHashLength {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, uint8(threads), passwordHashLength)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
