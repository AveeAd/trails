# API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication

Most endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <access_token>
```

---

## Authentication Endpoints

### 1. Register User

Create a new user account.

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "email": "user@example.com",
  "username": "johndoe",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response:** `201 Created`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "is_active": true,
  "is_verified": false,
  "created_at": "2024-01-15T10:30:00Z",
  "last_login_at": null
}
```

**Validation Rules:**
- `email`: Required, valid email format
- `username`: Required, 3-50 characters
- `password`: Required, minimum 8 characters
- `first_name`: Required
- `last_name`: Required

---

### 2. Login

Authenticate and receive JWT tokens.

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

**Error Responses:**
- `401 Unauthorized`: Invalid credentials
- `400 Bad Request`: Validation error

---

### 3. Refresh Token

Get a new access token using a refresh token.

**Endpoint:** `POST /auth/refresh`

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

---

### 4. Get Profile

Get authenticated user's profile.

**Endpoint:** `GET /auth/profile`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "is_active": true,
  "is_verified": false,
  "created_at": "2024-01-15T10:30:00Z",
  "last_login_at": "2024-01-15T11:00:00Z"
}
```

---

## OAuth 2.0 Endpoints

### 1. Authorization Endpoint

Initiate OAuth 2.0 authorization flow.

**Endpoint:** `GET /oauth/authorize`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Query Parameters:**
- `response_type` (required): `code` or `token`
- `client_id` (required): OAuth client ID
- `redirect_uri` (required): Callback URL
- `scope` (optional): Space-separated scopes
- `state` (optional): State parameter for CSRF protection
- `code_challenge` (optional): PKCE code challenge
- `code_challenge_method` (optional): `S256` or `plain`

**Example:**
```
GET /oauth/authorize?response_type=code&client_id=abc123&redirect_uri=https://app.example.com/callback&scope=read%20write&state=xyz&code_challenge=E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM&code_challenge_method=S256
```

**Response:** `302 Found`
```
Location: https://app.example.com/callback?code=AUTH_CODE&state=xyz
```

---

### 2. Token Endpoint

Exchange authorization code for access token.

**Endpoint:** `POST /oauth/token`

**Content-Type:** `application/x-www-form-urlencoded`

#### Authorization Code Grant

**Request Body:**
```
grant_type=authorization_code
code=AUTH_CODE
redirect_uri=https://app.example.com/callback
client_id=abc123
client_secret=secret123
code_verifier=dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk
```

#### Password Grant

**Request Body:**
```
grant_type=password
username=user@example.com
password=SecurePass123!
client_id=abc123
client_secret=secret123
scope=read write
```

#### Refresh Token Grant

**Request Body:**
```
grant_type=refresh_token
refresh_token=REFRESH_TOKEN
client_id=abc123
client_secret=secret123
```

#### Client Credentials Grant

**Request Body:**
```
grant_type=client_credentials
client_id=abc123
client_secret=secret123
scope=read
```

**Response:** `200 OK`
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "random_refresh_token_string",
  "scope": "read write"
}
```

---

### 3. Token Introspection

Check if a token is active and get metadata.

**Endpoint:** `POST /oauth/introspect`

**Content-Type:** `application/x-www-form-urlencoded`

**Request Body:**
```
token=ACCESS_TOKEN
token_type_hint=access_token
```

**Response:** `200 OK`

**Active Token:**
```json
{
  "active": true,
  "scope": "read write",
  "client_id": "abc123",
  "username": "johndoe",
  "token_type": "Bearer",
  "exp": 1705324800,
  "iat": 1705321200,
  "sub": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Inactive Token:**
```json
{
  "active": false
}
```

---

### 4. Token Revocation

Revoke an access or refresh token.

**Endpoint:** `POST /oauth/revoke`

**Content-Type:** `application/x-www-form-urlencoded`

**Request Body:**
```
token=ACCESS_TOKEN
```

**Response:** `200 OK`
```json
{
  "message": "token revoked successfully"
}
```

---

## Error Responses

All error responses follow this format:

```json
{
  "error": "error description"
}
```

### HTTP Status Codes

- `200 OK`: Successful request
- `201 Created`: Resource created successfully
- `302 Found`: Redirect (OAuth authorization)
- `400 Bad Request`: Invalid request parameters
- `401 Unauthorized`: Authentication required or failed
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server error

---

## PKCE Flow Example

### Step 1: Generate Code Verifier and Challenge

```bash
# Generate code verifier (random string)
CODE_VERIFIER=$(openssl rand -base64 32 | tr -d "=+/" | cut -c1-43)

# Generate code challenge (SHA256 hash of verifier)
CODE_CHALLENGE=$(echo -n $CODE_VERIFIER | openssl dgst -sha256 -binary | base64 | tr -d "=+/" | cut -c1-43)

echo "Code Verifier: $CODE_VERIFIER"
echo "Code Challenge: $CODE_CHALLENGE"
```

### Step 2: Authorization Request

```bash
curl -X GET "http://localhost:8080/api/v1/oauth/authorize?response_type=code&client_id=YOUR_CLIENT_ID&redirect_uri=YOUR_REDIRECT_URI&scope=read%20write&state=random_state&code_challenge=$CODE_CHALLENGE&code_challenge_method=S256" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -L
```

### Step 3: Token Request

```bash
curl -X POST http://localhost:8080/api/v1/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "code=AUTH_CODE_FROM_STEP_2" \
  -d "redirect_uri=YOUR_REDIRECT_URI" \
  -d "client_id=YOUR_CLIENT_ID" \
  -d "client_secret=YOUR_CLIENT_SECRET" \
  -d "code_verifier=$CODE_VERIFIER"
```

---

## Rate Limiting

Rate limiting configuration is available in `.env`:
```
RATE_LIMIT_MAX=100
RATE_LIMIT_WINDOW=1m
```

Implementation is ready but needs to be enabled in the middleware.

---

## Security Best Practices

1. **Always use HTTPS in production**
2. **Implement PKCE for public clients**
3. **Use strong, random JWT secrets**
4. **Rotate refresh tokens**
5. **Implement token blacklisting for logout**
6. **Set appropriate token expiry times**
7. **Validate redirect URIs strictly**
8. **Use state parameter for CSRF protection**

---

## Testing with cURL

### Complete Flow Example

```bash
# 1. Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "SecurePass123!",
    "first_name": "Test",
    "last_name": "User"
  }'

# 2. Login
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "SecurePass123!"
  }')

ACCESS_TOKEN=$(echo $RESPONSE | jq -r '.access_token')
REFRESH_TOKEN=$(echo $RESPONSE | jq -r '.refresh_token')

echo "Access Token: $ACCESS_TOKEN"

# 3. Get Profile
curl http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer $ACCESS_TOKEN"

# 4. Refresh Token
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\": \"$REFRESH_TOKEN\"}"
```
