package command_signing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type CommandPayload struct {
	CommandID    string
	TenantID     string
	RegionID     string
	DroneID      string
	OperatorID   string
	Kind         string
	FencingToken uint64
	Emergency    bool
	IssuedAt     time.Time
}

type SignedCommand struct {
	Payload   CommandPayload
	Signature string
}

type Signer struct {
	secret []byte
}

func NewSigner(secret string) *Signer {
	return &Signer{
		secret: []byte(strings.TrimSpace(secret)),
	}
}

func (s *Signer) Sign(p CommandPayload) (SignedCommand, error) {
	if s == nil || len(s.secret) == 0 {
		return SignedCommand{}, errors.New("signing secret is required")
	}
	if strings.TrimSpace(p.CommandID) == "" ||
		strings.TrimSpace(p.TenantID) == "" ||
		strings.TrimSpace(p.RegionID) == "" ||
		strings.TrimSpace(p.DroneID) == "" ||
		strings.TrimSpace(p.OperatorID) == "" ||
		strings.TrimSpace(p.Kind) == "" {
		return SignedCommand{}, errors.New("command fields are required")
	}
	if p.FencingToken == 0 {
		return SignedCommand{}, errors.New("fencing token is required")
	}
	if p.IssuedAt.IsZero() {
		p.IssuedAt = time.Now().UTC()
	} else {
		p.IssuedAt = p.IssuedAt.UTC()
	}

	sig := s.computeHMAC(p)
	return SignedCommand{
		Payload:   p,
		Signature: sig,
	}, nil
}

func (s *Signer) Verify(cmd SignedCommand) (bool, error) {
	if s == nil || len(s.secret) == 0 {
		return false, errors.New("signing secret is required")
	}
	if strings.TrimSpace(cmd.Signature) == "" {
		return false, nil
	}
	expected := s.computeHMAC(cmd.Payload)
	return hmac.Equal([]byte(cmd.Signature), []byte(expected)), nil
}

func (s *Signer) computeHMAC(p CommandPayload) string {
	canonical := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%d|%t|%d",
		strings.TrimSpace(p.CommandID),
		strings.TrimSpace(p.TenantID),
		strings.TrimSpace(p.RegionID),
		strings.TrimSpace(p.DroneID),
		strings.TrimSpace(p.OperatorID),
		strings.ToLower(strings.TrimSpace(p.Kind)),
		p.FencingToken,
		p.Emergency,
		p.IssuedAt.UTC().UnixNano(),
	)
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}