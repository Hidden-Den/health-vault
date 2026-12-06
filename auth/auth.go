package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	pbkdf2Iterations = 200_000
	pbkdf2KeyLen     = 32
	saltLen          = 16
	minPasscodeRunes = 4
)

// HashPasscode derives a random 16-byte salt and PBKDF2-SHA256 key for passcode storage.
func HashPasscode(passcode string) (saltHex, hashHex string, err error) {
	clean := strings.TrimSpace(passcode)
	if utf8.RuneCountInString(clean) < minPasscodeRunes {
		return "", "", errors.New("пароль должен содержать минимум 4 символа")
	}

	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", "", err
	}

	key, err := pbkdf2.Key(sha256.New, clean, salt, pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(salt), hex.EncodeToString(key), nil
}

// VerifyPasscode checks passcode against a stored hex salt and PBKDF2-SHA256 hash in constant time.
func VerifyPasscode(passcode, saltHex, hashHex string) bool {
	salt, err := hex.DecodeString(saltHex)
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := hex.DecodeString(hashHex)
	if err != nil || len(expected) == 0 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, strings.TrimSpace(passcode), salt, pbkdf2Iterations, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
