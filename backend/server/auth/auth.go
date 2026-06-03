package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists         = errors.New("user already exists")
	ErrNotAuthorized      = errors.New("oauth account not authorized")
)

type Service struct {
	db        *db.DB
	jwtSecret []byte
}

func NewService(database *db.DB, jwtSecret string) *Service {
	return &Service{db: database, jwtSecret: []byte(jwtSecret)}
}

func (s *Service) Register(username, password string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user, err := s.db.CreateUser(username, string(hash))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") && strings.Contains(err.Error(), "users.username") {
			return nil, ErrUserExists
		}
		return nil, err
	}
	return user, nil
}

func (s *Service) Login(username, password string) (string, error) {
	user, err := s.db.GetUserByUsername(username)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}
	return s.generateJWT(user.ID, user.Username)
}

func (s *Service) ValidateJWT(tokenStr string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(t *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *Service) ValidateAPIToken(tokenStr string) (*model.Token, error) {
	t, err := s.db.GetToken(tokenStr)
	if err != nil {
		return nil, errors.New("invalid token")
	}
	if t.ExpiresAt != nil && time.Now().After(*t.ExpiresAt) {
		return nil, errors.New("token expired")
	}
	return t, nil
}

func (s *Service) GenerateAPIToken(name, tokenType string, expiresAt *time.Time) (*model.Token, error) {
	return s.GenerateAPITokenWithCaps(name, tokenType, nil, expiresAt)
}

// GenerateAPITokenWithCaps creates a token with an explicit capability list.
// When capabilities is nil/empty, it falls back to the implicit set for the
// given tokenType (preserving backward compatibility with legacy callers).
func (s *Service) GenerateAPITokenWithCaps(name, tokenType string, capabilities []string, expiresAt *time.Time) (*model.Token, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	tokenStr := "ym_" + hex.EncodeToString(b)
	if len(capabilities) == 0 {
		capabilities = CapabilitiesForType(tokenType)
	}
	return s.db.CreateToken(name, tokenStr, tokenType, capabilities, expiresAt)
}

func (s *Service) ChangePassword(username, oldPassword, newPassword string) error {
	user, err := s.db.GetUserByUsername(username)
	if err != nil {
		return ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return ErrInvalidCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.UpdateUserPassword(user.ID, string(hash))
}

func (s *Service) OAuthLogin(provider, oauthID, identifier, email, username, avatarURL string) (string, error) {
	// Check whitelist
	isAdmin, err := s.db.IsOAuthAdmin(provider, identifier)
	if err != nil || !isAdmin {
		return "", ErrNotAuthorized
	}

	// Find existing user by OAuth identity
	user, err := s.db.GetUserByOAuth(provider, oauthID)
	if err != nil {
		// Create new user
		user, err = s.db.CreateOAuthUser(username, email, avatarURL, provider, oauthID)
		if err != nil {
			return "", err
		}
	}

	return s.generateJWT(user.ID, user.Username)
}

func (s *Service) generateJWT(userID int64, username string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   username,
		ID:        formatInt(userID),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func formatInt(i int64) string {
	return fmt.Sprintf("%d", i)
}
