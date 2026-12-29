package token

import (
	"simplebank/util"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestJWTMaker(t *testing.T) {
	maker, err := NewJWTMaker(util.RandomString(32))
	require.NoError(t, err)

	username := util.RandomOwner()
	durantion := time.Minute

	issuedAt := time.Now()
	expiredAt := issuedAt.Add(durantion)

	token,err := maker.CreateToken(username, durantion)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	payload, err := maker.VerifyToken(token)
	require.NoError(t, err)
	require.NotEmpty(t, payload)

	require.NotZero(t, payload.ID)
	require.Equal(t, username, payload.Username)
	require.WithinDuration(t, issuedAt, payload.IssuedAt, time.Second)
	require.WithinDuration(t, expiredAt, payload.ExpiredAt, time.Second)
}

func TestExpiredJWTToken(t *testing.T) {
	maker, err := NewJWTMaker((util.RandomString(32)))
	require.NoError(t, err)

	token, err := maker.CreateToken(util.RandomOwner(), -time.Minute)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	payload, err := maker.VerifyToken(token)
	require.Error(t, err)
	require.EqualError(t, err, ErrExpiredToken.Error())
	require.Nil(t, payload)
}

func TestInvalidJWTTokenAlgNone(t *testing.T) {
	payload := NewPayload(util.RandomOwner(), time.Minute)
  	claims := newJWTClaims(payload)

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	
	token,err := jwtToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	maker,err := NewJWTMaker(util.RandomString(32))
	require.NoError(t, err)


    verifiedPayload, err := maker.VerifyToken(token)
    require.ErrorIs(t, err, ErrInvalidToken)
    require.Nil(t, verifiedPayload)
	
}