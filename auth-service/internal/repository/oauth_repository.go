package repository

import (
	"fmt"

	"gorm.io/gorm"
	"trails.aveead.com/auth/internal/models"
)

type OAuthRepository interface {
	// Client methods
	CreateClient(client *models.OAuthClient) error
	GetClientByID(clientID string) (*models.OAuthClient, error)
	ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error)

	// Authorization code methods
	CreateAuthorizationCode(code *models.AuthorizationCode) error
	GetAuthorizationCode(code string) (*models.AuthorizationCode, error)
	DeleteAuthorizationCode(code string) error

	// Token methods
	CreateAccessToken(token *models.AccessToken) error
	GetAccessToken(token string) (*models.AccessToken, error)
	DeleteAccessToken(token string) error
	CreateRefreshToken(token *models.RefreshToken) error
	GetRefreshToken(token string) (*models.RefreshToken, error)
	DeleteRefreshToken(token string) error
}

type oauthRepository struct {
	db *gorm.DB
}

func NewOAuthRepository(db *gorm.DB) OAuthRepository {
	return &oauthRepository{db: db}
}

// Client methods

func (r *oauthRepository) CreateClient(client *models.OAuthClient) error {
	return r.db.Create(client).Error
}

func (r *oauthRepository) GetClientByID(clientID string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	err := r.db.First(&client, "client_id = ?", clientID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("client not found")
		}
		return nil, err
	}
	return &client, nil
}

func (r *oauthRepository) ValidateClient(clientID, clientSecret string) (*models.OAuthClient, error) {
	var client models.OAuthClient
	err := r.db.First(&client, "client_id = ? AND client_secret = ?", clientID, clientSecret).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("invalid client credentials")
		}
		return nil, err
	}
	return &client, nil
}

// Authorization code methods

func (r *oauthRepository) CreateAuthorizationCode(code *models.AuthorizationCode) error {
	return r.db.Create(code).Error
}

func (r *oauthRepository) GetAuthorizationCode(code string) (*models.AuthorizationCode, error) {
	var authCode models.AuthorizationCode
	err := r.db.First(&authCode, "code = ? AND expires_at > NOW()", code).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("authorization code not found or expired")
		}
		return nil, err
	}
	return &authCode, nil
}

func (r *oauthRepository) DeleteAuthorizationCode(code string) error {
	return r.db.Delete(&models.AuthorizationCode{}, "code = ?", code).Error
}

// Token methods

func (r *oauthRepository) CreateAccessToken(token *models.AccessToken) error {
	return r.db.Create(token).Error
}

func (r *oauthRepository) GetAccessToken(token string) (*models.AccessToken, error) {
	var accessToken models.AccessToken
	err := r.db.First(&accessToken, "token = ?", token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("token not found")
		}
		return nil, err
	}
	return &accessToken, nil
}

func (r *oauthRepository) DeleteAccessToken(token string) error {
	return r.db.Delete(&models.AccessToken{}, "token = ?", token).Error
}

func (r *oauthRepository) CreateRefreshToken(token *models.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *oauthRepository) GetRefreshToken(token string) (*models.RefreshToken, error) {
	var refreshToken models.RefreshToken
	err := r.db.First(&refreshToken, "token = ?", token).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("token not found")
		}
		return nil, err
	}
	return &refreshToken, nil
}

func (r *oauthRepository) DeleteRefreshToken(token string) error {
	return r.db.Delete(&models.RefreshToken{}, "token = ?", token).Error
}
