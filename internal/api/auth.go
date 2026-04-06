package api

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

// ---------------------------------------------------------------------------
// Auth handlers
// ---------------------------------------------------------------------------

type authRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// hashPassword creates a salted SHA-256 hash. The format is "salt:hash"
// where salt is 16 random bytes (hex-encoded). This is a significant
// improvement over the previous unsalted SHA-256, making rainbow-table
// attacks infeasible. For production at scale, consider golang.org/x/crypto/bcrypt.
func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	saltHex := hex.EncodeToString(salt)
	h := sha256.Sum256(append(salt, []byte(password)...))
	return saltHex + ":" + hex.EncodeToString(h[:]), nil
}

// checkPassword verifies a password against a "salt:hash" string.
func checkPassword(password, stored string) bool {
	// Split salt:hash
	parts := bytes.SplitN([]byte(stored), []byte(":"), 2)
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(string(parts[0]))
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(string(parts[1]))
	if err != nil {
		return false
	}
	h := sha256.Sum256(append(salt, []byte(password)...))
	return subtle.ConstantTimeCompare(h[:], expected) == 1
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}

	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid JSON")
		return
	}
	if len(req.Username) < 3 {
		writeError(w, 400, "username must be at least 3 characters")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, 400, "password must be at least 6 characters")
		return
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, 500, "failed to hash password")
		return
	}

	user, err := s.db.CreateUser(req.Username, hashed)
	if err != nil {
		writeError(w, 409, err.Error())
		return
	}

	// Auto-login after registration
	token, err := s.db.CreateSession(user.ID)
	if err != nil {
		writeError(w, 500, "failed to create session")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 30, // 30 days
	})

	writeJSON(w, 201, map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}

	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid JSON")
		return
	}

	user, err := s.db.GetUserByUsername(req.Username)
	if err != nil || !checkPassword(req.Password, user.PasswordHash) {
		writeError(w, 401, "invalid username or password")
		return
	}

	token, err := s.db.CreateSession(user.ID)
	if err != nil {
		writeError(w, 500, "failed to create session")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 30,
	})

	writeJSON(w, 200, map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}

	cookie, err := r.Cookie("session")
	if err == nil {
		_ = s.db.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	writeJSON(w, 200, map[string]string{"status": "logged out"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}

	cookie, err := r.Cookie("session")
	if err != nil {
		writeError(w, 401, "not authenticated")
		return
	}

	session, err := s.db.GetSession(cookie.Value)
	if err != nil {
		writeError(w, 401, "session expired")
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"user_id": session.UserID,
	})
}

// ---------------------------------------------------------------------------
// Google OAuth 2.0
// ---------------------------------------------------------------------------

func (s *Server) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if s.cfg.GoogleClientID == "" {
		writeError(w, 500, "Google Auth is not configured")
		return
	}

	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=profile email",
		url.QueryEscape(s.cfg.GoogleClientID),
		url.QueryEscape(s.cfg.GoogleCallbackURL),
	)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func (s *Server) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeError(w, 400, "missing authorization code")
		return
	}

	// Exchange code for token
	data := url.Values{}
	data.Set("client_id", s.cfg.GoogleClientID)
	data.Set("client_secret", s.cfg.GoogleClientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", s.cfg.GoogleCallbackURL)

	req, err := http.NewRequest("POST", "https://oauth2.googleapis.com/token", bytes.NewBufferString(data.Encode()))
	if err != nil {
		log.Printf("google oauth: failed to create token request: %v", err)
		writeError(w, 500, "failed to exchange token")
		return
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("google oauth: token exchange failed: %v", err)
		writeError(w, 500, "failed to exchange token")
		return
	}
	defer resp.Body.Close()

	var tokenRes struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenRes); err != nil || tokenRes.AccessToken == "" {
		writeError(w, 500, "failed to parse access token")
		return
	}

	// Get user info
	req2, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		log.Printf("google oauth: failed to create userinfo request: %v", err)
		writeError(w, 500, "failed to fetch user profile")
		return
	}
	req2.Header.Add("Authorization", "Bearer "+tokenRes.AccessToken)
	resp2, err := client.Do(req2)
	if err != nil {
		log.Printf("google oauth: userinfo fetch failed: %v", err)
		writeError(w, 500, "failed to fetch user profile")
		return
	}
	defer resp2.Body.Close()

	var userInfo struct {
		Id    string `json:"id"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&userInfo); err != nil {
		writeError(w, 500, "failed to parse user profile")
		return
	}

	user, err := s.db.GetOrCreateGoogleUser(userInfo.Id, userInfo.Email)
	if err != nil {
		writeError(w, 500, "failed to log in Google user")
		return
	}

	token, err := s.db.CreateSession(user.ID)
	if err != nil {
		log.Printf("google oauth: failed to create session for user %d: %v", user.ID, err)
		writeError(w, 500, "failed to create session")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 30,
	})

	http.Redirect(w, r, "/dashboard", http.StatusTemporaryRedirect)
}
