package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	sessionCookieName = "support_session"
	sessionLifetime   = time.Hour
	maxAuthBodyBytes  = 16 * 1024
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	TeamName string `json:"team_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type teamResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Email string `json:"email"`
}

func (s *server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeAuthJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.TeamName = strings.TrimSpace(req.TeamName)
	if req.Email == "" || req.TeamName == "" || len(req.Password) < 12 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email, team_name, and a password of at least 12 characters are required"})
		return
	}

	salt, digest, err := passwordDigest(req.Password)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create credentials"})
		return
	}

	tx, err := s.db.Begin(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to begin registration"})
		return
	}
	defer func() {
		if rollbackErr := tx.Rollback(r.Context()); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			log.Printf("failed to roll back registration: %v", rollbackErr)
		}
	}()

	var userID int64
	err = tx.QueryRow(r.Context(), "INSERT INTO users (email, password_salt, password_hash) VALUES ($1, $2, $3) RETURNING id", req.Email, salt, digest).Scan(&userID)
	if isUniqueViolation(err) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email or team already exists"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	var teamID int64
	err = tx.QueryRow(r.Context(), "INSERT INTO teams (name) VALUES ($1) RETURNING id", req.TeamName).Scan(&teamID)
	if isUniqueViolation(err) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email or team already exists"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create team"})
		return
	}

	if _, err := tx.Exec(r.Context(), "INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, 'owner')", teamID, userID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create team membership"})
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to finish registration"})
		return
	}

	writeJSON(w, http.StatusCreated, teamResponse{ID: teamID, Name: req.TeamName, Role: "owner", Email: req.Email})
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeAuthJSON(w, r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	var userID int64
	var salt, expected []byte
	err := s.db.QueryRow(r.Context(), "SELECT id, password_salt, password_hash FROM users WHERE email = $1", strings.TrimSpace(req.Email)).Scan(&userID, &salt, &expected)
	if err != nil || !passwordMatches(req.Password, salt, expected) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	token, tokenHash, err := newSessionToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create session"})
		return
	}
	expiresAt := time.Now().Add(sessionLifetime)
	if _, err := s.db.Exec(r.Context(), "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)", tokenHash, userID, expiresAt); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save session"})
		return
	}

	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: int(sessionLifetime.Seconds())})
	writeJSON(w, http.StatusOK, map[string]string{"status": "authenticated"})
}

func (s *server) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		if _, deleteErr := s.db.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash = $1", sessionTokenHash(cookie.Value)); deleteErr != nil {
			log.Printf("failed to delete session: %v", deleteErr)
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleTeam(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return
	}

	var team teamResponse
	err = s.db.QueryRow(r.Context(), `
		SELECT t.id, t.name, tm.role, u.email
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		JOIN team_members tm ON tm.user_id = u.id
		JOIN teams t ON t.id = tm.team_id
		WHERE s.token_hash = $1 AND s.expires_at > now()
	`, sessionTokenHash(cookie.Value)).Scan(&team.ID, &team.Name, &team.Role, &team.Email)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or expired session"})
		return
	}
	writeJSON(w, http.StatusOK, team)
}

func decodeAuthJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func passwordDigest(password string) ([]byte, []byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, err
	}
	digest, err := hashPassword(password, salt)
	return salt, digest, err
}

func hashPassword(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, 100_000, 32)
}

func passwordMatches(password string, salt, expected []byte) bool {
	actual, err := hashPassword(password, salt)
	if err != nil {
		return false
	}
	return len(actual) == len(expected) && subtle.ConstantTimeCompare(actual, expected) == 1
}

func newSessionToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, sessionTokenHash(token), nil
}

func sessionTokenHash(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
