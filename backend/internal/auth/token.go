// Package auth issues and verifies login tokens and protects routes.
// It knows nothing about HTTP request bodies or the users table.
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const issuer = "cvwo-forum"

var ErrInvalidToken = errors.New("invalid or expired token")

const (
	RenewWithin   = 30 * time.Minute   // renew when less than this is left
	MaxSessionAge = 7 * 24 * time.Hour // counted from login, never extended
)

// Session is what a valid token says about a login.
type Session struct {
	UserID    uuid.UUID
	LoginAt   time.Time // the token's "auth_time" claim
	ExpiresAt time.Time
}

// claims adds the login time, which renewal copies so the 7-day cap cannot be extended.
type claims struct {
	jwt.RegisteredClaims
	AuthTime *jwt.NumericDate `json:"auth_time,omitempty"`
}

// TokenService signs and verifies HS256 JWTs whose subject is the user ID.
type TokenService struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewTokenService(secret []byte, ttl time.Duration) *TokenService {
	return &TokenService{secret: secret, ttl: ttl, now: time.Now}
}

func (s *TokenService) TTL() time.Duration { return s.ttl }

// Issue returns a signed token for userID that expires after the TTL.
func (s *TokenService) Issue(userID uuid.UUID) (string, error) {
	now := s.now()
	return s.sign(userID, now, now, now.Add(s.ttl))
}

func (s *TokenService) sign(userID uuid.UUID, loginAt, issuedAt, expiresAt time.Time) (string, error) {
	c := claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		AuthTime: jwt.NewNumericDate(loginAt),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// Parse verifies the signature, algorithm, issuer and expiry, and returns the session.
// A token without auth_time is invalid.
func (s *TokenService) Parse(tokenString string) (Session, error) {
	var c claims
	_, err := jwt.ParseWithClaims(tokenString, &c,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		// Pinning the algorithm stops a forged token from choosing "none" or another algorithm.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil || c.AuthTime == nil || c.ExpiresAt == nil {
		return Session{}, ErrInvalidToken
	}

	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return Session{}, ErrInvalidToken
	}
	return Session{UserID: id, LoginAt: c.AuthTime.Time, ExpiresAt: c.ExpiresAt.Time}, nil
}

// Renew returns ok=false when no renewal is due. ttl is the time left on the new token.
// The new expiry is the earlier of now + TTL and login + MaxSessionAge.
func (s *TokenService) Renew(sess Session) (token string, ttl time.Duration, ok bool, err error) {
	now := s.now()
	if sess.ExpiresAt.Sub(now) >= RenewWithin {
		return "", 0, false, nil
	}
	expiresAt := now.Add(s.ttl)
	if limit := sess.LoginAt.Add(MaxSessionAge); limit.Before(expiresAt) {
		expiresAt = limit
	}
	if !expiresAt.After(sess.ExpiresAt) {
		return "", 0, false, nil
	}
	token, err = s.sign(sess.UserID, sess.LoginAt, now, expiresAt)
	if err != nil {
		return "", 0, false, err
	}
	return token, expiresAt.Sub(now), true, nil
}
