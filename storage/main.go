package storage

import "github.com/romitou/pegasus/structs"

var Users map[string]*structs.User

func AddUser(user *structs.User) {
	Users[user.AuthorizationCode] = user
}

func GetUser(authorizationCode string) *structs.User {
	return Users[authorizationCode]
}

func GetUserByAccessToken(accessToken string) *structs.User {
	for i := range Users {
		if Users[i].AccessToken == accessToken {
			return Users[i]
		}
	}
	return nil
}
