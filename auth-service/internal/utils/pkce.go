package utils

import (
	"crypto/sha256"
	"encoding/base64"
)

// VerifyPKCEChallenge verifies the PKCE code verifier against the challenge
func VerifyPKCEChallenge(verifier, challenge, method string) bool {
	if method == "" || method == "plain" {
		return verifier == challenge
	}

	if method == "S256" {
		hash := sha256.Sum256([]byte(verifier))
		computed := base64.RawURLEncoding.EncodeToString(hash[:])
		return computed == challenge
	}

	return false
}
