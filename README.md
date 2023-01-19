# 🛡️ Pegasus — Lightweight OAuth 2.0 Authorization Server

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)](https://golang.org)
[![Framework](https://img.shields.io/badge/Gin-v1.12-008ECF?logo=gin)](https://gin-gonic.com/)
[![Specification](https://img.shields.io/badge/RFC-6749%20(OAuth%202.0)-orange)](https://datatracker.ietf.org/doc/html/rfc6749)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen)]()

**Pegasus** is a lightweight, high-performance OAuth 2.0 Identity Provider (IdP) written in Go. Originally developed to power single-sign-on (SSO) and authorization delegation for **Skript-MC** services, Pegasus implements standard RFC 6749 authorization code flows with concurrency-safe storage, open-redirect mitigation, and minimal resource overhead.

---

## 📑 Table of Contents

- [Overview & Architecture](#-overview--architecture)
- [OAuth 2.0 Sequence Flow](#-oauth-20-sequence-flow)
- [Key Features](#-key-features)
- [Directory Structure](#-directory-structure)
- [API Reference](#-api-reference)
- [Getting Started](#-getting-started)
  - [Prerequisites](#prerequisites)
  - [Environment Variables](#environment-variables)
  - [Running the Server](#running-the-server)
  - [Running Tests](#running-tests)
- [Security Considerations](#-security-considerations)
- [License](#-license)

---

## 🏛️ Overview & Architecture

Pegasus serves as a standalone Identity & Authorization Provider. It offers:

1. **Low Latency & High Concurrency**: Built with Golang and the Gin HTTP framework, handling thousands of authorization requests with negligible memory consumption.
2. **Concurrent Safety**: In-memory repository protected by `sync.RWMutex` to eliminate data races under high parallel loads.
3. **Defense in Depth**: Open-redirect validation on callback URIs, state parameter propagation for CSRF prevention, and strict client credential validation.
4. **Developer-Friendly Ergonomics**: Clean separation between routing, storage, structures, and web templates.

### Technology Stack Justification

| Technology | Role | Justification |
| :--- | :--- | :--- |
| **Go** | Core Engine | Predictable low-latency garbage collection, native concurrency (`goroutines`), static compilation into single binary. |
| **Gin Gonic** | Web & Routing | Radix-tree based HTTP routing, idiomatic middleware chain, high throughput. |
| **Google UUID** | Token Generation | Cryptographically strong version-4 UUID generation for authorization codes and bearer tokens. |
| **Bootstrap 5** | UI Consent Form | Responsive, zero-bloat consent interface served via CDN with custom modern dark styling. |

---

## 🔄 OAuth 2.0 Sequence Flow

Pegasus adheres to the **RFC 6749 Authorization Code Grant** flow:

```mermaid
sequenceDiagram
    autonumber
    actor User as Resource Owner (User)
    participant Client as Client Application (e.g. Skript-MC)
    participant Pegasus as Pegasus Authorization Server
    participant API as Resource Endpoint (/api/core/me)

    Client->>User: Redirects to /oauth/authorize?client_id=...&redirect_uri=...&state=...
    User->>Pegasus: GET /oauth/authorize (Presents Consent Screen)
    User->>Pegasus: POST /oauth/authorize (Submits Credentials / Consent)
    Pegasus-->>Client: 302 Redirect to redirect_uri?code=AUTH_CODE&state=...
    Client->>Pegasus: POST /oauth/token (code + client_id + client_secret)
    Pegasus-->>Client: 200 OK {"access_token": "BEARER_TOKEN", "token_type": "Bearer"}
    Client->>API: GET /api/core/me (Header: Authorization: Bearer BEARER_TOKEN)
    API-->>Client: 200 OK User Profile & Groups (JSON)
```

---

## ✨ Key Features

- **Standard RFC 6749 Endpoints**: Complete authorization code grant cycle (`/oauth/authorize` & `/oauth/token`).
- **Profile Resource API**: `/api/core/me` supporting both query parameter and standard `Authorization: Bearer <token>` headers.
- **Thread-Safe In-Memory Store**: `sync.RWMutex` encapsulated repository allowing safe read-heavy and write workloads.
- **Anti-Open-Redirect Shield**: URL parsing and domain whitelisting to safeguard against redirection hijacking.
- **Health & Monitoring**: `/health` probe ready for Docker, Kubernetes, or cloud orchestrator liveness probes.

---

## 📂 Directory Structure

```bash
Pegasus/
├── assets/                    # Static UI stylesheets
│   └── style.css              # Lightweight theme overrides
├── routers/                   # HTTP Route handlers
│   ├── index.go               # Landing page & healthcheck handlers
│   └── oauth/                 # OAuth 2.0 protocol implementations
│       ├── authorize.go       # Authorize, Token and Me controllers
│       └── oauth_test.go      # End-to-end HTTP integration tests
├── storage/                   # Data persistence layer
│   ├── main.go                # Concurrent-safe in-memory store
│   └── storage_test.go        # Unit & race condition test suite
├── structs/                   # Domain models and entities
│   └── user.go                # User and PrimaryGroup data types
├── templates/                 # Server-side HTML templates
│   ├── index.html             # Server status dashboard
│   └── oauth.html             # User authorization & consent view
├── .env.example               # Template environment configuration
├── .gitattributes             # Git LF & Linguist overrides (100% Go)
├── .gitignore                # Production Go git ignore rules
├── go.mod                     # Go module definitions
├── go.sum                     # Cryptographic module checksums
├── LICENSE                    # MIT Open Source License
└── main.go                    # Application entry point & router setup
```

---

## 🔌 API Reference

### 1. Authorization Request
```http
GET /oauth/authorize?client_id={CLIENT_ID}&redirect_uri={REDIRECT_URI}&state={STATE}
```
*Displays the consent screen to the end user.*

### 2. Authorization Grant
```http
POST /oauth/authorize?client_id={CLIENT_ID}&redirect_uri={REDIRECT_URI}&state={STATE}
Content-Type: application/x-www-form-urlencoded

username=alice
```
*Returns `302 Found` redirecting to `{REDIRECT_URI}?code={AUTH_CODE}&state={STATE}`.*

### 3. Token Exchange
```http
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

client_id={CLIENT_ID}&client_secret={CLIENT_SECRET}&code={AUTH_CODE}
```
**Response (200 OK):**
```json
{
  "access_token": "a1b2c3d4-e5f6-7890-abcd-ef0123456789",
  "scope": "read",
  "token_type": "Bearer"
}
```

### 4. User Info Endpoint
```http
GET /api/core/me
Authorization: Bearer a1b2c3d4-e5f6-7890-abcd-ef0123456789
```
**Response (200 OK):**
```json
{
  "id": 145920,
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

---

## 🚀 Getting Started

### Prerequisites

- **Go**: Version `1.21` or higher installed ([Download Go](https://go.dev/dl/)).
- **Git**

### Environment Variables

Copy the example configuration file:

```bash
cp .env.example .env
```

Configure your parameters:

```ini
PORT=8080
SERVICE_NAME="Skript-MC"
CLIENT_ID=sample_client_id
CLIENT_SECRET=sample_client_secret
ALLOWED_REDIRECT_DOMAINS=localhost,127.0.0.1,romitou.fr
DEFAULT_EMAIL_DOMAIN=romitou.fr
```

### Running the Server

```bash
# Run directly with Go
go run main.go

# Or compile a standalone optimized binary
go build -ldflags="-s -w" -o bin/pegasus .
./bin/pegasus
```

### Running Tests

Execute the comprehensive test suite with Go's built-in race condition detector:

```bash
# Run all unit and integration tests
go test -v ./...

# Run with race detector to guarantee concurrent thread-safety
go test -race ./...
```

---

## 🔒 Security Considerations

- **Secrets Management**: No secret credentials or sensitive tokens are stored in source control. All credentials must be injected via environment variables.
- **Race Condition Immunity**: Storage mechanisms use strict read/write locks, validated by `go test -race`.
- **Open Redirect Hardening**: Redirect URIs are validated against configured host whitelists before execution.

---

## 📄 License

This project is licensed under the terms of the [MIT License](LICENSE).  
Copyright © 2022-2026 Romitou.
