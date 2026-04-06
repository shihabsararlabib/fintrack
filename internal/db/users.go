package db

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"fintrack/internal/models"
)

const sessionMaxAge = 30 * 24 * time.Hour // 30 days

// ---------------------------------------------------------------------------
// Users
// ---------------------------------------------------------------------------

func (d *DB) CreateUser(username, passwordHash string) (*models.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Check uniqueness
	for _, u := range d.data.Users {
		if strings.EqualFold(u.Username, username) {
			return nil, fmt.Errorf("username already taken")
		}
	}

	su := storageUser{
		ID:           d.data.NextUserID,
		Username:     username,
		PasswordHash: passwordHash,
	}
	d.data.NextUserID++
	d.data.Users = append(d.data.Users, su)
	if err := d.flush(); err != nil {
		return nil, err
	}
	u := fromStorageUser(su)
	return &u, nil
}

func (d *DB) GetUserByUsername(username string) (*models.User, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, su := range d.data.Users {
		if strings.EqualFold(su.Username, username) {
			u := fromStorageUser(su)
			return &u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (d *DB) GetOrCreateGoogleUser(googleID, email string) (*models.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 1. Find by GoogleID
	for _, su := range d.data.Users {
		if su.GoogleID == googleID {
			u := fromStorageUser(su)
			return &u, nil
		}
	}

	// 2. Find by email mapping to Username to link accounts
	for i, su := range d.data.Users {
		if strings.EqualFold(su.Username, email) {
			d.data.Users[i].GoogleID = googleID
			if err := d.flush(); err != nil {
				return nil, err
			}
			u := fromStorageUser(d.data.Users[i])
			return &u, nil
		}
	}

	// 3. Create new account
	su := storageUser{
		ID:           d.data.NextUserID,
		Username:     email,
		GoogleID:     googleID,
		PasswordHash: "",
	}
	d.data.NextUserID++
	d.data.Users = append(d.data.Users, su)
	if err := d.flush(); err != nil {
		return nil, err
	}
	u := fromStorageUser(su)
	return &u, nil
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

func (d *DB) CreateSession(userID int64) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Clean up expired sessions while we're here
	d.purgeExpiredSessions()

	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)

	s := models.Session{
		Token:     token,
		UserID:    userID,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	d.data.Sessions = append(d.data.Sessions, s)
	if err := d.flush(); err != nil {
		return "", err
	}
	return token, nil
}

func (d *DB) GetSession(token string) (*models.Session, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, s := range d.data.Sessions {
		if s.Token == token {
			// Enforce session expiry
			created, err := time.Parse(time.RFC3339, s.CreatedAt)
			if err != nil {
				return nil, fmt.Errorf("session expired")
			}
			if time.Since(created) > sessionMaxAge {
				return nil, fmt.Errorf("session expired")
			}
			return &s, nil
		}
	}
	return nil, fmt.Errorf("session not found")
}

func (d *DB) DeleteSession(token string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	for i, s := range d.data.Sessions {
		if s.Token == token {
			d.data.Sessions = append(d.data.Sessions[:i], d.data.Sessions[i+1:]...)
			return d.flush()
		}
	}
	return nil // no-op if not found
}

// purgeExpiredSessions removes sessions older than sessionMaxAge.
// IMPORTANT: Caller must hold d.mu write lock.
func (d *DB) purgeExpiredSessions() {
	var active []models.Session
	for _, s := range d.data.Sessions {
		created, err := time.Parse(time.RFC3339, s.CreatedAt)
		if err != nil {
			continue // discard unparseable sessions
		}
		if time.Since(created) <= sessionMaxAge {
			active = append(active, s)
		}
	}
	d.data.Sessions = active
}
