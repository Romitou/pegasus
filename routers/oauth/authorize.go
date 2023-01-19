package oauth

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/romitou/pegasus/storage"
	"github.com/romitou/pegasus/structs"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func Authorize(ctx *gin.Context) {
	if ctx.Query("client_id") != os.Getenv("CLIENT_ID") {
		ctx.Redirect(302, "/")
	}
	switch ctx.Request.Method {
	case "GET":
		ctx.HTML(http.StatusOK, "oauth.html", gin.H{
			"Service": "Skript-MC",
		})
	case "POST":
		username := ctx.PostForm("username")
		if username == "" {
			ctx.Redirect(http.StatusBadRequest, "/oauth/authorize")
			return
		}
		user := &structs.User{
			ID:                uint8(rand.Intn(9999)),
			Username:          username,
			Email:             strings.ToLower(username) + "@romitou.fr",
			AuthorizationCode: uuid.New().String(),
			AccessToken:       uuid.New().String(),
			PrimaryGroup: structs.PrimaryGroup{
				ID:   1,
				Name: "default",
			},
		}
		storage.AddUser(user)
		redirectUri, _ := url.QueryUnescape(ctx.Query("redirect_uri"))
		ctx.Redirect(302, redirectUri+"?state="+ctx.Query("state")+"&code="+user.AuthorizationCode)
		return
	}
}

func Token(ctx *gin.Context) {
	if ctx.PostForm("client_id") != os.Getenv("CLIENT_ID") {
		ctx.Status(400)
		return
	}
	if ctx.PostForm("client_secret") != os.Getenv("CLIENT_SECRET") {
		ctx.Status(400)
		return
	}
	user := storage.GetUser(ctx.PostForm("code"))
	ctx.JSON(200, gin.H{
		"access_token": user.AccessToken,
	})
	return
}
func Me(ctx *gin.Context) {
	accessToken := ctx.Query("access_token")
	user := storage.GetUserByAccessToken(accessToken)
	ctx.JSON(200, user)
	return
}
