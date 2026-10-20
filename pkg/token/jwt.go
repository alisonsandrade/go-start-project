// Package token fornece utilitários para geração, assinatura e validação de tokens de autenticação.
package token

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type CustomClaims struct {
	UserID       uuid.UUID `json:"user_id"`
	Email        string    `json:"email"`
	RoleID       uuid.UUID `json:"role_id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	IsSuperAdmin bool      `json:"is_super_admin"`
	jwt.RegisteredClaims
}

var DefaultTenantID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

type contextKey string

const ClaimsContextKey contextKey = "userClaims"

func GenerateToken(
	userID uuid.UUID,
	email string,
	roleID uuid.UUID,
	secretKey string,
	expHours int,
	isSuperAdmin bool,
	tenantIDs ...uuid.UUID,
) (string, error) {
	var tenantID uuid.UUID
	if len(tenantIDs) > 0 {
		tenantID = tenantIDs[0]
	}

	claims := CustomClaims{
		UserID:       userID,
		Email:        email,
		RoleID:       roleID,
		TenantID:     tenantID,
		IsSuperAdmin: isSuperAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(expHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func ValidateToken(tokenString, secretKey string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inesperado")
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("token inválido ou expirado")
}

func GenerateSecureToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
