package presentation

import (
	"app/domain"
	"crypto/rand"
	_"fmt"
	"net/http"
	_ "os"
	"strings"

	"github.com/gorilla/sessions"
)

const SECRET = "123456789"

var store = newStore()

func newStore() *sessions.CookieStore {
	s := sessions.NewCookieStore(secret())
	s.Options.HttpOnly = true
	s.Options.SameSite = http.SameSiteLaxMode
	return s
}

func secret() []byte {
	key := SECRET //os.Getenv(SECRET)
	if key != "" {
		return []byte(key)
	}
	key_generated := make([]byte, 32)
	rand.Read(key_generated)
	return key_generated
}
func GetUserId(r *http.Request) int {
	s, _ := store.Get(r, "session")
	v, ok := s.Values["user_id"].(int)
	if !ok {
		return -1
	}
	return v
}
func IsAdmin(r *http.Request) bool {
	return domain.IsAdmin(GetUserId(r))
}
func IsAutentificated(r *http.Request) bool {
	id := GetUserId(r)
	
	if id != -1 {
		return true
	}
	return false
}

// Login записывает пользователя в сессию. Вызывается после проверки пароля.
func LoginUser(w http.ResponseWriter, r *http.Request, userID int) error {
	s, _ := store.Get(r, "session")
	s.Values["user_id"] = userID
	// s.Values["is_admin"] = isAdmin
	return s.Save(r, w)
}

// Logout удаляет сессию.
func LogoutUser(w http.ResponseWriter, r *http.Request) error {
	s, _ := store.Get(r, "session")
	delete(s.Values, "user_id")
	s.Options.MaxAge = -1
	return s.Save(r, w)
}

// RequireLogin: страница только для вошедших.
func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := GetUserId(r)
		if uid == -1 {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				WriteErrors(w, http.StatusUnauthorized, "Необходимо войти в аккаунт")
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return RequireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !IsAdmin(r) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				WriteErrors(w, http.StatusForbidden, "Доступ запрещён")
				return
			}
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}
