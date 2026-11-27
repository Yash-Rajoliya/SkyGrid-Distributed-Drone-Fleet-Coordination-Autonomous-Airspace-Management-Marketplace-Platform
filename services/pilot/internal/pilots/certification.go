package pilots

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidCertification = errors.New("invalid pilot certification")

type CertificationType string

const (
	CertificationRemotePilot CertificationType = "REMOTE_PILOT"
	CertificationCommercial  CertificationType = "COMMERCIAL"
	CertificationAdvanced    CertificationType = "ADVANCED"
)

type Certification struct {
	ID             string
	PilotID        string
	Type           CertificationType
	CertificateNo  string
	IssuedAt       time.Time
	ExpiresAt      time.Time
	Verified       bool
}

func ValidateCertification(c Certification, now time.Time) error {
	if c.PilotID == "" {
		return fmt.Errorf("%w: pilot_id is required", ErrInvalidCertification)
	}

	if c.CertificateNo == "" {
		return fmt.Errorf(
			"%w: certificate_no is required",
			ErrInvalidCertification,
		)
	}

	switch c.Type {
	case CertificationRemotePilot,
		CertificationCommercial,
		CertificationAdvanced:
	default:
		return fmt.Errorf(
			"%w: unsupported certification type",
			ErrInvalidCertification,
		)
	}

	if c.IssuedAt.IsZero() || c.ExpiresAt.IsZero() {
		return fmt.Errorf(
			"%w: issue and expiry dates are required",
			ErrInvalidCertification,
		)
	}

	if !c.ExpiresAt.After(c.IssuedAt) {
		return fmt.Errorf(
			"%w: expiration must be after issue date",
			ErrInvalidCertification,
		)
	}

	if c.ExpiresAt.Before(now) {
		return fmt.Errorf(
			"%w: certification has expired",
			ErrInvalidCertification,
		)
	}

	if !c.Verified {
		return fmt.Errorf(
			"%w: certification is not verified",
			ErrInvalidCertification,
		)
	}

	return nil
}

func IsExpiringSoon(c Certification, now time.Time, window time.Duration) bool {
	if c.ExpiresAt.IsZero() {
		return true
	}

	return !c.ExpiresAt.After(now.Add(window))
}