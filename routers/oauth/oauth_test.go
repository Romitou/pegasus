package oauth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/romitou/pegasus/storage"
	"github.com/romitou/pegasus/structs"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.LoadHTMLGlob("../../templates/*")
	r.GET("/oauth/authorize", Authorize)
	r.POST("/oauth/authorize", Authorize)
	r.POST("/oauth/token", Token)
	r.GET("/api/core/me", Me)
	return r
}

func TestAuthorizeMissingClientID(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/oauth/authorize?client_id=wrong-client", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized, got %d", resp.Code)
	}
}

func TestAuthorizeInvalidRedirectURI(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/oauth/authorize?client_id=test-client&redirect_uri=invalid-scheme", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", resp.Code)
	}
}

func TestAuthorizeGET_Success(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/oauth/authorize?client_id=test-client&redirect_uri=https://example.com/callback&state=xyz", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.Code)
	}
}

func TestAuthorizePOST_Success(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	router := setupTestRouter()
	storage.Reset()

	form := url.Values{}
	form.Add("username", "TestDev")

	req, _ := http.NewRequest("POST", "/oauth/authorize?client_id=test-client&redirect_uri=https://example.com/callback&state=xyz", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusFound {
		t.Fatalf("expected 302 Found, got %d", resp.Code)
	}

	location := resp.Header().Get("Location")
	if !strings.HasPrefix(location, "https://example.com/callback?") {
		t.Fatalf("unexpected redirect location: %s", location)
	}
	if !strings.Contains(location, "code=") || !strings.Contains(location, "state=xyz") {
		t.Errorf("location missing code or state: %s", location)
	}
}

func TestTokenEndpoint_InvalidClient(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	os.Setenv("CLIENT_SECRET", "test-secret")
	router := setupTestRouter()

	form := url.Values{}
	form.Add("client_id", "wrong-id")
	form.Add("client_secret", "wrong-secret")
	form.Add("code", "valid-code")

	req, _ := http.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized, got %d", resp.Code)
	}
}

func TestTokenEndpoint_InvalidCode(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	os.Setenv("CLIENT_SECRET", "test-secret")
	router := setupTestRouter()
	storage.Reset()

	form := url.Values{}
	form.Add("client_id", "test-client")
	form.Add("client_secret", "test-secret")
	form.Add("code", "non-existent-code")

	req, _ := http.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request, got %d", resp.Code)
	}
}

func TestTokenAndMeFlow(t *testing.T) {
	os.Setenv("CLIENT_ID", "test-client")
	os.Setenv("CLIENT_SECRET", "test-secret")
	router := setupTestRouter()
	storage.Reset()

	// 1. Authorize user
	storage.AddUser(&structs.User{
		ID:                42,
		Username:          "Alice",
		Email:             "alice@romitou.fr",
		AuthorizationCode: "auth-code-valid",
		AccessToken:       "access-token-secret-123",
		PrimaryGroup: structs.PrimaryGroup{
			ID:   1,
			Name: "admin",
		},
	})

	// 2. Exchange code for token
	tokenForm := url.Values{}
	tokenForm.Add("client_id", "test-client")
	tokenForm.Add("client_secret", "test-secret")
	tokenForm.Add("code", "auth-code-valid")

	tokenReq, _ := http.NewRequest("POST", "/oauth/token", strings.NewReader(tokenForm.Encode()))
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokenResp := httptest.NewRecorder()
	router.ServeHTTP(tokenResp, tokenReq)

	if tokenResp.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /oauth/token, got %d", tokenResp.Code)
	}

	var tokenData map[string]interface{}
	_ = json.Unmarshal(tokenResp.Body.Bytes(), &tokenData)
	if tokenData["access_token"] != "access-token-secret-123" {
		t.Errorf("unexpected token: %v", tokenData["access_token"])
	}

	// 3. Query Me endpoint with Bearer header
	meReq, _ := http.NewRequest("GET", "/api/core/me", nil)
	meReq.Header.Set("Authorization", "Bearer access-token-secret-123")
	meResp := httptest.NewRecorder()
	router.ServeHTTP(meResp, meReq)

	if meResp.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/core/me, got %d", meResp.Code)
	}

	var userData structs.User
	_ = json.Unmarshal(meResp.Body.Bytes(), &userData)
	if userData.Username != "Alice" || userData.Email != "alice@romitou.fr" {
		t.Errorf("unexpected user data: %+v", userData)
	}
}
