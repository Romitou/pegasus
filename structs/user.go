package structs

type PrimaryGroup struct {
	ID   uint8
	Name string
}

type User struct {
	ID                uint8        `json:"id"`
	Username          string       `json:"name"`
	Email             string       `json:"email"`
	AuthorizationCode string       `json:"authorization_code"`
	AccessToken       string       `json:"access_token"`
	PrimaryGroup      PrimaryGroup `json:"primaryGroup"`
}
