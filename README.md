# Pegasus

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Gin](https://img.shields.io/badge/Gin-v1.12-008ECF?logo=gin)](https://gin-gonic.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Pegasus is a minimal OAuth 2.0 authorization server written in Go, originally created to handle authentication for Skript-MC services. It implements the standard authorization code grant (RFC 6749) with in-memory storage, built for scenarios where you need a fast, standalone identity provider without the footprint of heavy solutions like Keycloak or Ory Hydra.

---

## How it works

Pegasus handles the standard OAuth 2.0 authorization code flow:

1. The client application redirects the user to `/oauth/authorize` with its `client_id`, `redirect_uri`, and optional `state`.
2. The user reviews and submits the consent form.
3. Pegasus generates a short-lived authorization code and redirects back to the client application.
4. The client exchanges this code for a bearer access token via a POST request to `/oauth/token`.
5. The client queries `/api/core/me` using the bearer token to retrieve user identity details.

---

## Endpoints

### Authorization
- `GET /oauth/authorize`: Renders the consent screen. Requires `client_id` and a valid `redirect_uri`.
- `POST /oauth/authorize`: Validates credentials, creates the user identity and authorization code, then redirects back to `redirect_uri`.

### Token exchange
- `POST /oauth/token`: Exchanges the temporary authorization code for a bearer access token.
  - Parameters (form data): `client_id`, `client_secret`, `code`.

```bash
curl -X POST http://localhost:8080/oauth/token \
  -d "client_id=my_client_id" \
  -d "client_secret=my_client_secret" \
  -d "code=authorization_code_here"
```

Response:
```json
{
  "access_token": "a1b2c3d4-e5f6-7890-abcd-ef0123456789",
  "token_type": "Bearer",
  "scope": "read"
}
```

### User info
- `GET /api/core/me`: Returns identity details for the authenticated user. Supports both `Authorization: Bearer <token>` and `?access_token=<token>`.

```bash
curl http://localhost:8080/api/core/me \
  -H "Authorization: Bearer a1b2c3d4-e5f6-7890-abcd-ef0123456789"
```

Response:
```json
{
  "id": 142058,
  "name": "alice",
  "email": "alice@romitou.fr",
  "authorization_code": "...",
  "access_token": "...",
  "primaryGroup": {
    "id": 1,
    "name": "default"
  }
}
```

### Health check
- `GET /health`: JSON probe endpoint (`{"status": "healthy", "service": "pegasus"}`) for uptime monitoring and container checks.

---

## Project structure

- `main.go`: Application entrypoint, routing definition, and server startup.
- `routers/`: HTTP handlers for the landing page, healthcheck, and OAuth flow (`/oauth/authorize`, `/oauth/token`, `/api/core/me`).
- `storage/`: In-memory thread-safe user and token store protected by `sync.RWMutex`.
- `structs/`: Core data structures (`User`, `PrimaryGroup`).
- `templates/`: HTML templates for the landing and authorization consent screens.
- `assets/`: Styling resources.

---

## Getting started

### Requirements
- Go 1.21 or later

### Setup

1. Clone the repository and copy the environment template:
   ```bash
   cp .env.example .env
   ```

2. Adjust variables in `.env` as needed:
   ```ini
   PORT=8080
   SERVICE_NAME="Skript-MC"
   CLIENT_ID=my_client_id
   CLIENT_SECRET=my_client_secret
   ALLOWED_REDIRECT_DOMAINS=localhost,127.0.0.1,romitou.fr
   DEFAULT_EMAIL_DOMAIN=romitou.fr
   ```

3. Run the application:
   ```bash
   go run main.go
   ```

   Or build a production binary:
   ```bash
   go build -ldflags="-s -w" -o bin/pegasus .
   ./bin/pegasus
   ```

### Running tests

The test suite covers storage concurrency, token validation, and endpoint integration. Use the Go race detector to verify thread safety:

```bash
go test -v -race ./...
```

---

## Implementation notes

- Concurrency: User and token state is stored in an in-memory repository protected by `sync.RWMutex` to prevent data races under concurrent requests.
- Redirect validation: Callback URLs are validated against `ALLOWED_REDIRECT_DOMAINS` to prevent open-redirect exploits.
- Language detection: The HTML and CSS templates are excluded from GitHub's language stats via `.gitattributes`, keeping the repository classified as pure Go.

---

## License

MIT - Romitou
