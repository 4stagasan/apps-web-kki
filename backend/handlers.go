package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "session"

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

type App struct {
	cfg       Config
	store     *Store
	dummyHash []byte // dipakai supaya waktu respons login tidak membocorkan user ada/tidak
}

// ---------- helper ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "format permintaan tidak valid")
		return false
	}
	return true
}

func newToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	hash = hashToken(token)
	return
}

// Yang disimpan di database hanya hash token, bukan token aslinya.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *App) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(a.cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (a *App) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   a.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ---------- middleware ----------

type ctxKey struct{}

func currentUser(ctx context.Context) AuthUser {
	u, _ := ctx.Value(ctxKey{}).(AuthUser)
	return u
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "silakan login terlebih dahulu")
			return
		}
		user, err := a.store.FindSession(r.Context(), hashToken(c.Value))
		if errors.Is(err, sql.ErrNoRows) {
			a.clearSessionCookie(w)
			writeError(w, http.StatusUnauthorized, "sesi tidak valid atau sudah berakhir")
			return
		}
		if err != nil {
			log.Printf("cek sesi gagal: %v", err)
			writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, user)
		next(w, r.WithContext(ctx))
	}
}

func (a *App) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r.Context()).Role != "admin" {
			writeError(w, http.StatusForbidden, "hanya admin yang boleh mengakses")
			return
		}
		next(w, r)
	})
}

// ---------- handler ----------

func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Email = strings.TrimSpace(in.Email)
	in.Username = strings.TrimSpace(in.Username)

	if addr, err := mail.ParseAddress(in.Email); err != nil || addr.Address != in.Email {
		writeError(w, http.StatusBadRequest, "format email tidak valid")
		return
	}
	if !usernameRe.MatchString(in.Username) {
		writeError(w, http.StatusBadRequest, "username 3-30 karakter, hanya huruf, angka, dan underscore")
		return
	}
	// bcrypt hanya membaca 72 byte pertama, jadi lebih dari itu ditolak saja
	if len(in.Password) < 8 || len(in.Password) > 72 {
		writeError(w, http.StatusBadRequest, "kata sandi harus 8-72 karakter")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}

	if err := a.store.CreateUser(r.Context(), in.Email, in.Username, string(hash)); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "email atau username sudah dipakai")
			return
		}
		log.Printf("register gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "pendaftaran berhasil"})
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Identifier string `json:"identifier"` // email atau username
		Password   string `json:"password"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Identifier = strings.TrimSpace(in.Identifier)
	if in.Identifier == "" || in.Password == "" {
		writeError(w, http.StatusBadRequest, "email/username dan kata sandi wajib diisi")
		return
	}

	user, hash, err := a.store.FindUserByIdentifier(r.Context(), in.Identifier)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(a.dummyHash, []byte(in.Password))
		writeError(w, http.StatusUnauthorized, "email/username atau kata sandi salah")
		return
	}
	if err != nil {
		log.Printf("login gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "email/username atau kata sandi salah")
		return
	}

	token, tokenHash, err := newToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	if err := a.store.CreateSession(r.Context(), user.ID, tokenHash, r.UserAgent(), clientIP(r), a.cfg.SessionTTL); err != nil {
		log.Printf("buat sesi gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}

	a.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, user)
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r.Context())
	if err := a.store.DeleteSession(r.Context(), u.SessionID); err != nil {
		log.Printf("logout gagal: %v", err)
	}
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "berhasil keluar"})
}

func (a *App) handleProfile(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r.Context())
	n, err := a.store.CountActiveSessions(r.Context(), u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	writeJSON(w, http.StatusOK, UserRow{User: u.User, ActiveSessions: n})
}

func (a *App) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers(r.Context())
	if err != nil {
		log.Printf("list user gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (a *App) handleForceLogout(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	if _, err := a.store.GetUser(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "pengguna tidak ditemukan")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}

	n, err := a.store.DeleteUserSessions(r.Context(), id)
	if err != nil {
		log.Printf("force logout gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "pengguna dikeluarkan", "sessions_removed": n})
}
