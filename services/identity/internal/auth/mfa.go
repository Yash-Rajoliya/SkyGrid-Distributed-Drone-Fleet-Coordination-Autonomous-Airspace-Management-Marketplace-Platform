package auth

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

var (
	ErrInvalidMFASecret  = errors.New("invalid mfa secret")
	ErrInvalidMFACode    = errors.New("invalid mfa code")
	ErrMFALockedOut      = errors.New("mfa retry limit exceeded")
	ErrAccountNameReq    = errors.New("account name is required")
)

const (
	defaultMaxMFAAttempts = 5
	defaultLockoutTTL     = 5 * time.Minute
)

type retryState struct {
	failures  int
	lockedUntil time.Time
}

type MFAService struct {
	issuer      string
	maxAttempts int
	lockoutTTL  time.Duration

	mu       sync.Mutex
	attempts map[string]*retryState
}

func NewMFAService(issuer string) *MFAService {
	return &MFAService{
		issuer:      strings.TrimSpace(issuer),
		maxAttempts: defaultMaxMFAAttempts,
		lockoutTTL:  defaultLockoutTTL,
		attempts:    make(map[string]*retryState),
	}
}

func (s *MFAService) GenerateSecret(
	accountName string,
) (*otp.Key, error) {
	accountName = strings.TrimSpace(accountName)

	if accountName == "" {
		return nil, ErrAccountNameReq
	}

	key, err := totp.Generate(
		totp.GenerateOpts{
			Issuer:      s.issuer,
			AccountName: accountName,
			Period:      30,
			SecretSize:  32,
			Digits:      otp.DigitsSix,
			Algorithm:   otp.AlgorithmSHA1,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("generate totp secret: %w", err)
	}

	return key, nil
}

func (s *MFAService) Validate(
	secret string,
	code string,
) bool {
	valid, err := s.ValidateWithIdentity(secret, secret, code)
	return err == nil && valid
}

func (s *MFAService) ValidateWithIdentity(
	attemptKey string,
	secret string,
	code string,
) (bool, error) {
	secret = strings.TrimSpace(secret)
	code = strings.TrimSpace(code)
	attemptKey = strings.TrimSpace(attemptKey)

	if secret == "" {
		return false, ErrInvalidMFASecret
	}

	if len(code) != 6 || !isAllDigits(code) {
		s.recordFailure(attemptKey)
		return false, ErrInvalidMFACode
	}

	now := timeNow()
	if s.isLocked(attemptKey, now) {
		return false, ErrMFALockedOut
	}

	ok, err := totp.ValidateCustom(
		code,
		secret,
		now,
		totp.ValidateOpts{
			Period:    30,
			Skew:      1,
			Digits:    otp.DigitsSix,
			Algorithm: otp.AlgorithmSHA1,
		},
	)
	if err != nil || !ok {
		s.recordFailure(attemptKey)
		return false, ErrInvalidMFACode
	}

	s.resetAttempts(attemptKey)
	return true, nil
}

func (s *MFAService) isLocked(key string, now time.Time) bool {
	if s == nil || key == "" {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	st, ok := s.attempts[key]
	if !ok {
		return false
	}

	if !st.lockedUntil.IsZero() && now.Before(st.lockedUntil) {
		return true
	}

	if !st.lockedUntil.IsZero() && !now.Before(st.lockedUntil) {
		delete(s.attempts, key)
	}

	return false
}

func (s *MFAService) recordFailure(key string) {
	if s == nil || key == "" {
		return
	}

	now := timeNow()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.attempts == nil {
		s.attempts = make(map[string]*retryState)
	}

	st, ok := s.attempts[key]
	if !ok {
		st = &retryState{}
		s.attempts[key] = st
	}

	if !st.lockedUntil.IsZero() && !now.Before(st.lockedUntil) {
		st.failures = 0
		st.lockedUntil = time.Time{}
	}

	st.failures++
	if st.failures >= s.maxAttempts {
		st.lockedUntil = now.Add(s.lockoutTTL)
	}
}

func (s *MFAService) resetAttempts(key string) {
	if s == nil || key == "" {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.attempts, key)
}

func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

var timeNow = func() time.Time {
	return time.Now()
}