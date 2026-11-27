
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	Subject   string   `json:"sub"`
	TenantID string   `json:"tenant_id,omitempty"`
	Roles    []string `json:"roles,omitempty"`
	ExpiresAt int64    `json:"exp"`
	IssuedAt int64    `json:"iat"`
}

type header struct {
	Algorithm string `json:"alg"`
	Type     string `json:"typ"`
}

func SignToken(
	claims Claims,
	secret []byte,
) (string, error) {
	if len(secret) < 32 {
		return "", errors.New(
			"secret must be at least 32 bytes",
		)
	}

	h, err := json.Marshal(header{
		Algorithm: "HS256",
		Type:      "JWT",
	})
	if err != nil {
		return "", err
	}

	p, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedHeader :=
		base64.RawURLEncoding.EncodeToString(h)

	encodedPayload :=
		base64.RawURLEncoding.EncodeToString(p)

	message := encodedHeader + "." + encodedPayload

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(message))

	signature :=
		base64.RawURLEncoding.EncodeToString(
			mac.Sum(nil),
		)

	return message + "." + signature, nil
}

func VerifyToken(
	token string,
	secret []byte,
	now time.Time,
) (Claims, error) {
	var claims Claims

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return claims, errors.New("malformed token")
	}

	message := parts[0] + "." + parts[1]

	signature, err :=
		base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return claims, errors.New("malformed signature")
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(message))

	if !hmac.Equal(signature, mac.Sum(nil)) {
		return claims, errors.New("invalid signature")
	}

	payload, err :=
		base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims, err
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		return claims, err
	}

	if claims.ExpiresAt <= now.Unix() {
		return claims, errors.New("token expired")
	}

	if claims.Subject == "" {
		return claims, errors.New("missing subject")
	}

	return claims, nil
}
