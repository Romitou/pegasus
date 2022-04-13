package storage

import (
	"sync"

	"github.com/romitou/pegasus/structs"
)

// Repository encapsulates thread-safe in-memory storage for OAuth users and tokens.
type Repository struct {
	mu    sync.RWMutex
	users map[string]*structs.User
}

var defaultRepo = &Repository{
	users: make(map[string]*structs.User),
}

// Reset clears all in-memory users (primarily useful in test suites).
func Reset() {
	defaultRepo.mu.Lock()
	defer defaultRepo.mu.Unlock()
	defaultRepo.users = make(map[string]*structs.User)
}

// AddUser stores a user by their authorization code in a concurrent-safe manner.
func AddUser(user *structs.User) {
	defaultRepo.mu.Lock()
	defer defaultRepo.mu.Unlock()
	defaultRepo.users[user.AuthorizationCode] = user
}

// GetUser retrieves a user by their authorization code.
func GetUser(authorizationCode string) *structs.User {
	defaultRepo.mu.RLock()
	defer defaultRepo.mu.RUnlock()
	return defaultRepo.users[authorizationCode]
}

// GetUserByAccessToken retrieves a user by their issued access token.
func GetUserByAccessToken(accessToken string) *structs.User {
	defaultRepo.mu.RLock()
	defer defaultRepo.mu.RUnlock()
	for _, user := range defaultRepo.users {
		if user.AccessToken == accessToken {
			return user
		}
	}
	return nil
}
