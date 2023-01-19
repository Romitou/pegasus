package storage

import (
	"fmt"
	"sync"
	"testing"

	"github.com/romitou/pegasus/structs"
)

func TestAddAndGetUser(t *testing.T) {
	Reset()

	user := &structs.User{
		ID:                1001,
		Username:          "Alice",
		Email:             "alice@example.com",
		AuthorizationCode: "auth-code-123",
		AccessToken:       "token-abc",
		PrimaryGroup: structs.PrimaryGroup{
			ID:   1,
			Name: "admin",
		},
	}

	AddUser(user)

	retrieved := GetUser("auth-code-123")
	if retrieved == nil {
		t.Fatalf("expected user to be found, got nil")
	}
	if retrieved.Username != "Alice" {
		t.Errorf("expected username Alice, got %s", retrieved.Username)
	}

	notFound := GetUser("non-existent-code")
	if notFound != nil {
		t.Errorf("expected nil for non-existent code, got %v", notFound)
	}
}

func TestGetUserByAccessToken(t *testing.T) {
	Reset()

	user := &structs.User{
		ID:                1002,
		Username:          "Bob",
		Email:             "bob@example.com",
		AuthorizationCode: "code-456",
		AccessToken:       "token-xyz",
	}

	AddUser(user)

	retrieved := GetUserByAccessToken("token-xyz")
	if retrieved == nil {
		t.Fatalf("expected user with token-xyz, got nil")
	}
	if retrieved.Username != "Bob" {
		t.Errorf("expected username Bob, got %s", retrieved.Username)
	}

	notFound := GetUserByAccessToken("invalid-token")
	if notFound != nil {
		t.Errorf("expected nil for invalid token, got %v", notFound)
	}
}

func TestConcurrentAccess(t *testing.T) {
	Reset()

	const workers = 50
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	// Concurrent writers
	for i := 0; i < workers; i++ {
		go func(id int) {
			defer wg.Done()
			code := fmt.Sprintf("code-%d", id)
			token := fmt.Sprintf("token-%d", id)
			AddUser(&structs.User{
				ID:                uint(id),
				Username:          fmt.Sprintf("User%d", id),
				AuthorizationCode: code,
				AccessToken:       token,
			})
		}(i)
	}

	// Concurrent readers
	for i := 0; i < workers; i++ {
		go func(id int) {
			defer wg.Done()
			code := fmt.Sprintf("code-%d", id)
			_ = GetUser(code)
			token := fmt.Sprintf("token-%d", id)
			_ = GetUserByAccessToken(token)
		}(i)
	}

	wg.Wait()
}
