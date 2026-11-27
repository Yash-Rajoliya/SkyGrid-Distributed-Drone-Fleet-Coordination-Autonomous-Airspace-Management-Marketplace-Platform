package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

var (
	ErrInvalidMFASecret = errors.New("invalid mfa secret")
	ErrInvalidMFACode   = errors.New("invalid mfa code")
)

type MFAService struct {
	issuer string
}

func NewMFAService(issuer string) *MFAService {
	return &MFAService{
		issuer: strings.TrimSpace(issuer),
	}
}

func (s *MFAService) GenerateSecret(
	accountName string,
) (*otp.Key, error) {
	accountName = strings.TrimSpace(accountName)

	if accountName == "" {
		return nil, errors.New("account name is required")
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
	secret = strings.TrimSpace(secret)
	code = strings.TrimSpace(code)

	if secret == "" || len(code) != 6 {
		return false
	}

	ok, err := totp.ValidateCustom(
		code,
		secret,
		timeNow(),
		totp.ValidateOpts{
			Period:    30,
			Skew:      1,
			Digits:    otp.DigitsSix,
			Algorithm: otp.AlgorithmSHA1,
		},
	)

	return err == nil && ok
}

var timeNow = func() time.Time {
	return time.Now()
}