//go:build !darwin || !cgo

package auth

import "errors"

// BiometricAvailable reports whether platform biometric authentication is available.
func BiometricAvailable() bool {
	return false
}

// EvaluateBiometric is unavailable on non-macOS or non-cgo builds.
func EvaluateBiometric(_ string) error {
	return errors.New("biometric authentication unavailable on this platform")
}
