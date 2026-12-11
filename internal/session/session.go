package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	cookieName = "space_adventure_session"
	sessionTTL = 7 * 24 * time.Hour
)

type Manager struct {
	key []byte
}

func NewManager(secret string) (*Manager, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("session signing secret is required")
	}
	key := sha256.Sum256([]byte("space-adventure/session/v1:" + secret))
	return &Manager{key: key[:]}, nil
}

func (m *Manager) SetUserID(w http.ResponseWriter, r *http.Request, userID int8) {
	expiresAt := time.Now().Add(sessionTTL).Unix()
	payload := strconv.FormatInt(int64(userID), 10) + "." + strconv.FormatInt(expiresAt, 10)
	value := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + m.sign(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		Expires:  time.Unix(expiresAt, 0),
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *Manager) Clear(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *Manager) UserID(r *http.Request) (int8, bool) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return 0, false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return 0, false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, false
	}
	payload := string(payloadBytes)
	if !hmac.Equal([]byte(parts[1]), []byte(m.sign(payload))) {
		return 0, false
	}
	values := strings.Split(payload, ".")
	if len(values) != 2 {
		return 0, false
	}
	userID, err := strconv.ParseInt(values[0], 10, 8)
	if err != nil || userID <= 0 {
		return 0, false
	}
	expiresAt, err := strconv.ParseInt(values[1], 10, 64)
	if err != nil || time.Now().Unix() >= expiresAt {
		return 0, false
	}
	return int8(userID), true
}

func (m *Manager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.key)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
