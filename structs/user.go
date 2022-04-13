package structs

// PrimaryGroup represents a user's role or primary permission group.
type PrimaryGroup struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// User represents an authenticated identity managed by Pegasus.
type User struct {
	ID                uint         `json:"id"`
	Username          string       `json:"name"`
	Email             string       `json:"email"`
	AuthorizationCode string       `json:"authorization_code"`
	AccessToken       string       `json:"access_token"`
	PrimaryGroup      PrimaryGroup `json:"primaryGroup"`
}
