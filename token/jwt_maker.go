package token

import (
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

const minSecretKeySize = 32

type JWTMaker struct {
	secretKey string
}

type jwtClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}
func newJWTClaims(payload *Payload) jwtClaims {
    return jwtClaims{
        Username: payload.Username,
        RegisteredClaims: jwt.RegisteredClaims{
            ID:        payload.ID.String(),
            IssuedAt:  jwt.NewNumericDate(payload.IssuedAt),
            ExpiresAt: jwt.NewNumericDate(payload.ExpiredAt),
        },
    }
}

func NewJWTMaker(secretKey string) (Maker, error) {
	if len(secretKey) < minSecretKeySize {
		return nil, fmt.Errorf("invalid key size: must be at least %d characters", minSecretKeySize)
	}

	return &JWTMaker{secretKey}, nil
}

func (maker *JWTMaker) CreateToken(username string, duration time.Duration) (string, error) {
   payload := NewPayload(username, duration)
    claims := newJWTClaims(payload)

    jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return jwtToken.SignedString([]byte(maker.secretKey))
}

func (maker *JWTMaker) VerifyToken(token string) (*Payload, error) {
 var claims jwtClaims

	// Provide the secret key for signature verification
    keyFunc := func(_ *jwt.Token) (any, error) {
        return []byte(maker.secretKey), nil
    }

    // Parse and validate the token
    _, err := jwt.ParseWithClaims(
        token,
        &claims,
        keyFunc,
        jwt.WithValidMethods([]string{"HS256"}),
        jwt.WithExpirationRequired(),
    )

    // Check if the token has expired
    if errors.Is(err, jwt.ErrTokenExpired) {
        return nil, ErrExpiredToken
    }

    // Reject invalid tokens or missing required claims
    if err != nil || claims.IssuedAt == nil || claims.Username == "" {
        return nil, ErrInvalidToken
    }

    // Parse the token ID as a UUID
    id, err := uuid.Parse(claims.ID)
    if err != nil {
        return nil, ErrInvalidToken
    }

    // Convert JWT claims back to the application payload
    return &Payload{
        ID:        id,
        Username:  claims.Username,
        IssuedAt:  claims.IssuedAt.Time,
        ExpiredAt: claims.ExpiresAt.Time,
    }, nil
}
