package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

func hashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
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

	user, err := s.db.CreateUser(req.Username, hashPassword(req.Password))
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
	if err != nil || user.PasswordHash != hashPassword(req.Password) {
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
		s.db.DeleteSession(cookie.Value)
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

	req, _ := http.NewRequest("POST", "https://oauth2.googleapis.com/token", bytes.NewBufferString(data.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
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
	req2, _ := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	req2.Header.Add("Authorization", "Bearer "+tokenRes.AccessToken)
	resp2, err := client.Do(req2)
	if err != nil {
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

	token, _ := s.db.CreateSession(user.ID)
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
