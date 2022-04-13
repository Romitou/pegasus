package oauth

import (
	"crypto/rand"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/romitou/pegasus/storage"
	"github.com/romitou/pegasus/structs"
)

// generateUserID securely generates a random numeric ID.
func generateUserID() uint {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return 100000
	}
	return uint(n.Int64() + 100000)
}

// isAllowedRedirect validates the redirect URI to prevent Open Redirect vulnerabilities.
func isAllowedRedirect(redirectUri string) bool {
	if redirectUri == "" {
		return false
	}
	parsed, err := url.Parse(redirectUri)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return false
	}
	if allowed := os.Getenv("ALLOWED_REDIRECT_DOMAINS"); allowed != "" {
		domains := strings.Split(allowed, ",")
		matched := false
		for _, d := range domains {
			if strings.TrimSpace(d) == parsed.Host {
				matched = true
				break
			}
		}
		return matched
	}
	return true
}

// Authorize handles GET (display consent screen) and POST (generate authorization code).
func Authorize(ctx *gin.Context) {
	expectedClientID := os.Getenv("CLIENT_ID")
	if expectedClientID == "" || ctx.Query("client_id") != expectedClientID {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":             "unauthorized_client",
			"error_description": "Invalid or missing client_id parameter",
		})
		return
	}

	rawRedirectURI := ctx.Query("redirect_uri")
	redirectURI, err := url.QueryUnescape(rawRedirectURI)
	if err != nil || !isAllowedRedirect(redirectURI) {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "Invalid or disallowed redirect_uri parameter",
		})
		return
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "Skript-MC"
	}

	switch ctx.Request.Method {
	case http.MethodGet:
		ctx.HTML(http.StatusOK, "oauth.html", gin.H{
			"Service":     serviceName,
			"ClientID":    expectedClientID,
			"RedirectURI": redirectURI,
			"State":       ctx.Query("state"),
		})
		return

	case http.MethodPost:
		username := strings.TrimSpace(ctx.PostForm("username"))
		if username == "" {
			ctx.HTML(http.StatusBadRequest, "oauth.html", gin.H{
				"Service":     serviceName,
				"ClientID":    expectedClientID,
				"RedirectURI": redirectURI,
				"State":       ctx.Query("state"),
				"Error":       "Username cannot be empty",
			})
			return
		}

		emailDomain := os.Getenv("DEFAULT_EMAIL_DOMAIN")
		if emailDomain == "" {
			emailDomain = "romitou.fr"
		}

		user := &structs.User{
			ID:                generateUserID(),
			Username:          username,
			Email:             strings.ToLower(username) + "@" + emailDomain,
			AuthorizationCode: uuid.New().String(),
			AccessToken:       uuid.New().String(),
			PrimaryGroup: structs.PrimaryGroup{
				ID:   1,
				Name: "default",
			},
		}
		storage.AddUser(user)

		state := ctx.Query("state")
		targetURL, parseErr := url.Parse(redirectURI)
		if parseErr != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_redirect_uri"})
			return
		}

		q := targetURL.Query()
		q.Set("code", user.AuthorizationCode)
		if state != "" {
			q.Set("state", state)
		}
		targetURL.RawQuery = q.Encode()

		ctx.Redirect(http.StatusFound, targetURL.String())
		return

	default:
		ctx.AbortWithStatus(http.StatusMethodNotAllowed)
		return
	}
}

// Token handles the exchange of an authorization code for an access token (RFC 6749 §4.1.3).
func Token(ctx *gin.Context) {
	expectedClientID := os.Getenv("CLIENT_ID")
	expectedClientSecret := os.Getenv("CLIENT_SECRET")

	clientID := ctx.PostForm("client_id")
	clientSecret := ctx.PostForm("client_secret")

	if expectedClientID == "" || clientID != expectedClientID ||
		expectedClientSecret == "" || clientSecret != expectedClientSecret {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":             "invalid_client",
			"error_description": "Client authentication failed",
		})
		return
	}

	code := ctx.PostForm("code")
	if code == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "Missing authorization code",
		})
		return
	}

	user := storage.GetUser(code)
	if user == nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_grant",
			"error_description": "Authorization code is invalid or has expired",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"access_token": user.AccessToken,
		"token_type":   "Bearer",
		"scope":        "read",
	})
}

// Me retrieves the authenticated user's profile resource.
func Me(ctx *gin.Context) {
	accessToken := ctx.Query("access_token")
	if accessToken == "" {
		authHeader := ctx.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			accessToken = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if accessToken == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":             "unauthorized",
			"error_description": "Missing access token",
		})
		return
	}

	user := storage.GetUserByAccessToken(accessToken)
	if user == nil {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error":             "invalid_token",
			"error_description": "The access token provided is expired or invalid",
		})
		return
	}

	ctx.JSON(http.StatusOK, user)
}
