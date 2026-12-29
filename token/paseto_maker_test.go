package token

import (
	"simplebank/util"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPasetoMaker(t *testing.T) {
	maker, err := NewPasetoMaker(util.RandomString(32))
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

func TestExpiredPasetoToken(t *testing.T) {
	maker, err := NewPasetoMaker((util.RandomString(32)))
	require.NoError(t, err)

	token, err := maker.CreateToken(util.RandomOwner(), -time.Minute)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	payload, err := maker.VerifyToken(token)
	require.Error(t, err)
	require.EqualError(t, err, ErrExpiredToken.Error())
	require.Nil(t, payload)
}

func TestPasetoTokenWrongKey(t *testing.T) {
	makerA, err := NewPasetoMaker(strings.Repeat("a", 32))
	require.NoError(t, err)

	makerB, err := NewPasetoMaker(strings.Repeat("b", 32))
	require.NoError(t, err)
	
	token, err := makerA.CreateToken(util.RandomOwner(), time.Minute)
	require.NoError(t, err)

	payload, err := makerB.VerifyToken(token)
	require.ErrorIs(t, err, ErrInvalidToken)
	require.Nil(t, payload)
}

func TestInvalidPasetoKeySize(t *testing.T) {
 maker, err := NewPasetoMaker(util.RandomString(31))
    require.Error(t, err)
    require.Nil(t, maker)

    maker, err = NewPasetoMaker(util.RandomString(33))
    require.Error(t, err)
    require.Nil(t, maker)
}