package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"trails.aveead.com/auth/internal/config"
	"trails.aveead.com/auth/internal/models"
	"trails.aveead.com/auth/internal/repository"
	"trails.aveead.com/auth/internal/utils"
)

type OAuthService interface {
	// Authorization flow
	Authorize(req *models.AuthorizeRequest, userID uuid.UUID) (string, error)

	// Token operations
	IssueToken(req *models.TokenRequest) (*models.TokenResponse, error)
	IntrospectToken(req *models.IntrospectRequest) (*models.IntrospectResponse, error)
	RevokeToken(token string) error

	// Client operations
	CreateClient(name string, redirectURIs, grantTypes, scopes []string) (*models.OAuthClient, error)
	ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error)
}

type oauthService struct {
	oauthRepo  repository.OAuthRepository
	userRepo   repository.UserRepository
	jwtManager *utils.JWTManager
	config     config.OAuthConfig
}

func NewOAuthService(
	oauthRepo repository.OAuthRepository,
	userRepo repository.UserRepository,
	jwtManager *utils.JWTManager,
	cfg config.OAuthConfig,
) OAuthService {
	return &oauthService{
		oauthRepo:  oauthRepo,
		userRepo:   userRepo,
		jwtManager: jwtManager,
		config:     cfg,
	}
}

func (s *oauthService) Authorize(req *models.AuthorizeRequest, userID uuid.UUID) (string, error) {
	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return "", fmt.Errorf("validation error: %w", err)
	}

	// Validate client
	client, err := s.oauthRepo.GetClientByID(req.ClientID)
	if err != nil {
		return "", fmt.Errorf("invalid client: %w", err)
	}

	// Validate redirect URI
	validRedirect := false
	for _, uri := range client.RedirectURIs {
		if uri == req.RedirectURI {
			validRedirect = true
			break
		}
	}
	if !validRedirect {
		return "", fmt.Errorf("invalid redirect URI")
	}

	// Generate authorization code
	code, err := utils.GenerateAuthorizationCode()
	if err != nil {
		return "", fmt.Errorf("failed to generate authorization code: %w", err)
	}

	// Store authorization code
	authCode := &models.AuthorizationCode{
		Code:                code,
		ClientID:            req.ClientID,
		UserID:              userID,
		RedirectURI:         req.RedirectURI,
		Scope:               req.Scope,
		ExpiresAt:           time.Now().Add(s.config.AuthorizationCodeExpiry),
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
	}

	if err := s.oauthRepo.CreateAuthorizationCode(authCode); err != nil {
		return "", fmt.Errorf("failed to store authorization code: %w", err)
	}

	return code, nil
}

func (s *oauthService) IssueToken(req *models.TokenRequest) (*models.TokenResponse, error) {
	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Validate client
	client, err := s.oauthRepo.ValidateClient(req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid client credentials: %w", err)
	}

	switch req.GrantType {
	case "authorization_code":
		return s.handleAuthorizationCodeGrant(req, client)
	case "refresh_token":
		return s.handleRefreshTokenGrant(req, client)
	case "password":
		return s.handlePasswordGrant(req, client)
	case "client_credentials":
		return s.handleClientCredentialsGrant(req, client)
	default:
		return nil, fmt.Errorf("unsupported grant type: %s", req.GrantType)
	}
}

func (s *oauthService) handleAuthorizationCodeGrant(req *models.TokenRequest, client *models.OAuthClient) (*models.TokenResponse, error) {
	// Get authorization code
	authCode, err := s.oauthRepo.GetAuthorizationCode(req.Code)
	if err != nil {
		return nil, fmt.Errorf("invalid authorization code: %w", err)
	}

	// Validate client
	if authCode.ClientID != req.ClientID {
		return nil, fmt.Errorf("client mismatch")
	}

	// Validate redirect URI
	if authCode.RedirectURI != req.RedirectURI {
		return nil, fmt.Errorf("redirect URI mismatch")
	}

	// Validate PKCE if present
	if authCode.CodeChallenge != "" {
		if !utils.VerifyPKCEChallenge(req.CodeVerifier, authCode.CodeChallenge, authCode.CodeChallengeMethod) {
			return nil, fmt.Errorf("invalid code verifier")
		}
	}

	// Delete authorization code (one-time use)
	if err := s.oauthRepo.DeleteAuthorizationCode(req.Code); err != nil {
		return nil, fmt.Errorf("failed to delete authorization code: %w", err)
	}

	// Get user
	user, err := s.userRepo.GetByID(authCode.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Generate tokens
	return s.generateTokens(user, client, authCode.Scope)
}

func (s *oauthService) handleRefreshTokenGrant(req *models.TokenRequest, client *models.OAuthClient) (*models.TokenResponse, error) {
	// Get refresh token
	refreshToken, err := s.oauthRepo.GetRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Validate client
	if refreshToken.ClientID != req.ClientID {
		return nil, fmt.Errorf("client mismatch")
	}

	// Get user
	user, err := s.userRepo.GetByID(refreshToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Generate new tokens
	return s.generateTokens(user, client, refreshToken.Scope)
}

func (s *oauthService) handlePasswordGrant(req *models.TokenRequest, client *models.OAuthClient) (*models.TokenResponse, error) {
	// Get user by username (email)
	user, err := s.userRepo.GetByEmail(req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if err := utils.VerifyPassword(req.Password, user.PasswordHash); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	return s.generateTokens(user, client, req.Scope)
}

func (s *oauthService) handleClientCredentialsGrant(req *models.TokenRequest, client *models.OAuthClient) (*models.TokenResponse, error) {
	// For client credentials, we don't have a user
	// Generate access token without user context
	accessToken, err := utils.GenerateRandomString(64)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Store access token
	token := &models.AccessToken{
		Token:     accessToken,
		ClientID:  client.ClientID,
		UserID:    uuid.Nil, // No user for client credentials
		Scope:     req.Scope,
		ExpiresAt: time.Now().Add(s.config.AccessTokenExpiry),
	}

	if err := s.oauthRepo.CreateAccessToken(token); err != nil {
		return nil, fmt.Errorf("failed to store access token: %w", err)
	}

	return &models.TokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.config.AccessTokenExpiry.Seconds()),
		Scope:       req.Scope,
	}, nil
}

func (s *oauthService) generateTokens(user *models.User, client *models.OAuthClient, scope string) (*models.TokenResponse, error) {
	// Generate JWT access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Username, scope)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshTokenStr, err := utils.GenerateRandomString(64)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store tokens
	accessTokenModel := &models.AccessToken{
		Token:     accessToken,
		ClientID:  client.ClientID,
		UserID:    user.ID,
		Scope:     scope,
		ExpiresAt: time.Now().Add(s.config.AccessTokenExpiry),
	}

	refreshTokenModel := &models.RefreshToken{
		Token:     refreshTokenStr,
		ClientID:  client.ClientID,
		UserID:    user.ID,
		Scope:     scope,
		ExpiresAt: time.Now().Add(s.config.RefreshTokenExpiry),
	}

	if err := s.oauthRepo.CreateAccessToken(accessTokenModel); err != nil {
		return nil, fmt.Errorf("failed to store access token: %w", err)
	}

	if err := s.oauthRepo.CreateRefreshToken(refreshTokenModel); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &models.TokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.config.AccessTokenExpiry.Seconds()),
		RefreshToken: refreshTokenStr,
		Scope:        scope,
	}, nil
}

func (s *oauthService) IntrospectToken(req *models.IntrospectRequest) (*models.IntrospectResponse, error) {
	// Try to get access token
	token, err := s.oauthRepo.GetAccessToken(req.Token)
	if err != nil {
		// Token not found or expired
		return &models.IntrospectResponse{Active: false}, nil
	}

	// Get user
	user, err := s.userRepo.GetByID(token.UserID)
	if err != nil {
		return &models.IntrospectResponse{Active: false}, nil
	}

	return &models.IntrospectResponse{
		Active:    true,
		Scope:     token.Scope,
		ClientID:  token.ClientID,
		Username:  user.Username,
		TokenType: "Bearer",
		ExpiresAt: token.ExpiresAt.Unix(),
		IssuedAt:  token.CreatedAt.Unix(),
		Subject:   user.ID.String(),
	}, nil
}

func (s *oauthService) RevokeToken(token string) error {
	// Try to delete as access token
	if err := s.oauthRepo.DeleteAccessToken(token); err == nil {
		return nil
	}

	// Try to delete as refresh token
	return s.oauthRepo.DeleteRefreshToken(token)
}

func (s *oauthService) CreateClient(name string, redirectURIs, grantTypes, scopes []string) (*models.OAuthClient, error) {
	clientID, err := utils.GenerateClientID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate client ID: %w", err)
	}

	clientSecret, err := utils.GenerateClientSecret()
	if err != nil {
		return nil, fmt.Errorf("failed to generate client secret: %w", err)
	}

	// Hash client secret
	hashedSecret, err := utils.HashPassword(clientSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to hash client secret: %w", err)
	}

	client := &models.OAuthClient{
		ClientID:     clientID,
		ClientSecret: hashedSecret,
		Name:         name,
		RedirectURIs: redirectURIs,
		GrantTypes:   grantTypes,
		Scopes:       scopes,
		IsActive:     true,
	}

	if err := s.oauthRepo.CreateClient(client); err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// Return client with unhashed secret (only time it's visible)
	client.ClientSecret = clientSecret
	return client, nil
}

func (s *oauthService) ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error) {
	return s.oauthRepo.ValidateClient(clientID, clientSecret)
}
