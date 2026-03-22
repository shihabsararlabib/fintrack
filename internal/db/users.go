package db

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"fintrack/internal/models"
)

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

	u := models.User{
		ID:           d.data.NextUserID,
		Username:     username,
		PasswordHash: passwordHash,
	}
	d.data.NextUserID++
	d.data.Users = append(d.data.Users, u)
	if err := d.flush(); err != nil {
		return nil, err
	}
	return &u, nil
}

func (d *DB) GetUserByUsername(username string) (*models.User, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, u := range d.data.Users {
		if strings.EqualFold(u.Username, username) {
			return &u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (d *DB) GetOrCreateGoogleUser(googleID, email string) (*models.User, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 1. Find by GoogleID
	for _, u := range d.data.Users {
		if u.GoogleID == googleID {
			return &u, nil
		}
	}

	// 2. Find by email mapping to Username to link accounts
	for i, u := range d.data.Users {
		if strings.EqualFold(u.Username, email) {
			d.data.Users[i].GoogleID = googleID
			if err := d.flush(); err != nil {
				return nil, err
			}
			return &d.data.Users[i], nil
		}
	}

	// 3. Create new account
	u := models.User{
		ID:           d.data.NextUserID,
		Username:     email,
		GoogleID:     googleID,
		PasswordHash: "",
	}
	d.data.NextUserID++
	d.data.Users = append(d.data.Users, u)
	if err := d.flush(); err != nil {
		return nil, err
	}
	return &u, nil
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

func (d *DB) CreateSession(userID int64) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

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
