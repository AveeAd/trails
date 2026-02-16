package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"trails.aveead.com/auth/internal/models"
	"trails.aveead.com/auth/internal/service"
)

type OAuthHandler struct {
	oauthService service.OAuthService
}

func NewOAuthHandler(oauthService service.OAuthService) *OAuthHandler {
	return &OAuthHandler{
		oauthService: oauthService,
	}
}

// Authorize godoc
// @Summary OAuth2 authorization endpoint
// @Description Initiate OAuth2 authorization flow
// @Tags oauth
// @Produce json
// @Param response_type query string true "Response type (code or token)"
// @Param client_id query string true "Client ID"
// @Param redirect_uri query string true "Redirect URI"
// @Param scope query string false "Requested scopes"
// @Param state query string false "State parameter"
// @Param code_challenge query string false "PKCE code challenge"
// @Param code_challenge_method query string false "PKCE code challenge method"
// @Success 302 {string} string "Redirect to redirect_uri with code"
// @Failure 400 {object} map[string]string
// @Router /oauth/authorize [get]
func (h *OAuthHandler) Authorize(c *fiber.Ctx) error {
	var req models.AuthorizeRequest
	if err := c.QueryParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request parameters",
		})
	}

	// In a real implementation, you would:
	// 1. Show a login page if user is not authenticated
	// 2. Show a consent page for the user to approve the authorization
	// 3. Get the user ID from the authenticated session

	// For this example, we'll assume the user is authenticated
	// and extract user_id from the context (set by auth middleware)
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "user not authenticated",
		})
	}

	code, err := h.oauthService.Authorize(&req, userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Redirect to client's redirect URI with authorization code
	redirectURL := req.RedirectURI + "?code=" + code
	if req.State != "" {
		redirectURL += "&state=" + req.State
	}

	return c.Redirect(redirectURL, fiber.StatusFound)
}

// Token godoc
// @Summary OAuth2 token endpoint
// @Description Exchange authorization code for access token
// @Tags oauth
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param grant_type formData string true "Grant type"
// @Param code formData string false "Authorization code (for authorization_code grant)"
// @Param redirect_uri formData string false "Redirect URI (for authorization_code grant)"
// @Param client_id formData string true "Client ID"
// @Param client_secret formData string true "Client secret"
// @Param refresh_token formData string false "Refresh token (for refresh_token grant)"
// @Param username formData string false "Username (for password grant)"
// @Param password formData string false "Password (for password grant)"
// @Param scope formData string false "Requested scopes"
// @Param code_verifier formData string false "PKCE code verifier"
// @Success 200 {object} models.TokenResponse
// @Failure 400 {object} map[string]string
// @Router /oauth/token [post]
func (h *OAuthHandler) Token(c *fiber.Ctx) error {
	var req models.TokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	token, err := h.oauthService.IssueToken(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(token)
}

// Introspect godoc
// @Summary Token introspection endpoint
// @Description Check if a token is active and get its metadata
// @Tags oauth
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param token formData string true "Token to introspect"
// @Param token_type_hint formData string false "Token type hint"
// @Success 200 {object} models.IntrospectResponse
// @Failure 400 {object} map[string]string
// @Router /oauth/introspect [post]
func (h *OAuthHandler) Introspect(c *fiber.Ctx) error {
	var req models.IntrospectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	response, err := h.oauthService.IntrospectToken(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(response)
}

// Revoke godoc
// @Summary Token revocation endpoint
// @Description Revoke an access or refresh token
// @Tags oauth
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param token formData string true "Token to revoke"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /oauth/revoke [post]
func (h *OAuthHandler) Revoke(c *fiber.Ctx) error {
	token := c.FormValue("token")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "token is required",
		})
	}

	if err := h.oauthService.RevokeToken(token); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "token revoked successfully",
	})
}
