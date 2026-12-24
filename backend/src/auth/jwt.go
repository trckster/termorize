package auth

import (
	"strconv"
	"termorize/src/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func IssueJWT(userID uint) string {
	return IssueJWTFor(userID, config.GetJWTExpirationTime())
}

func IssueJWTFor(userID uint, lifetime time.Duration) string {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(int(userID)),
		ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		IssuedAt:  jwt.NewNumericDate(now),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, _ := token.SignedString([]byte(config.GetSecret()))

	return signedToken
}

func DecodeJWT(token string) (uint, error) {
	id, _, err := DecodeSession(token)
	return id, err
}

func DecodeSession(token string) (uint, time.Time, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.GetSecret()), nil
	}, jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return 0, time.Time{}, err
	}

	sub, _ := claims.GetSubject()
	userID, err := strconv.Atoi(sub)
	if err != nil {
		return 0, time.Time{}, err
	}

	return uint(userID), claims.ExpiresAt.Time, nil
}
