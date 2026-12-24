package auth

import (
	"strconv"
	"termorize/src/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func IssueJWT(userID uint) string {
	return IssueJWTFor(userID, config.GetJWTExpirationTime())
}

func IssueJWTFor(userID uint, lifetime time.Duration) string {
	return RenewJWT(userID, uuid.NewString(), lifetime)
}

func RenewJWT(userID uint, sessionID string, lifetime time.Duration) string {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		ID:        sessionID,
		Subject:   strconv.Itoa(int(userID)),
		ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		IssuedAt:  jwt.NewNumericDate(now),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, _ := token.SignedString([]byte(config.GetSecret()))

	return signedToken
}

type Session struct {
	UserID    uint
	ID        string
	ExpiresAt time.Time
}

func DecodeSession(token string) (Session, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.GetSecret()), nil
	}, jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return Session{}, err
	}

	sub, _ := claims.GetSubject()
	userID, err := strconv.Atoi(sub)
	if err != nil {
		return Session{}, err
	}

	if claims.ID == "" {
		// Pre-upgrade tokens had no jti and were identical for logins in the same second.
		claims.ID = "legacy:" + sub + ":" + strconv.FormatInt(claims.ExpiresAt.Unix(), 10)
	}
	return Session{UserID: uint(userID), ID: claims.ID, ExpiresAt: claims.ExpiresAt.Time}, nil
}
