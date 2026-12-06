package auth

import "testing"

func TestHashAndVerifyPasscode(t *testing.T) {
	salt1, hash1, err := HashPasscode("1234")
	if err != nil {
		t.Fatalf("HashPasscode failed: %v", err)
	}
	salt2, hash2, err := HashPasscode("1234")
	if err != nil {
		t.Fatalf("HashPasscode second call failed: %v", err)
	}
	if salt1 == salt2 || hash1 == hash2 {
		t.Fatalf("expected unique random salts per call")
	}
	if !VerifyPasscode("1234", salt1, hash1) {
		t.Fatalf("expected valid passcode to verify")
	}
	if VerifyPasscode("9999", salt1, hash1) {
		t.Fatalf("expected wrong passcode to fail")
	}
}

func TestHashPasscodeTooShort(t *testing.T) {
	if _, _, err := HashPasscode("123"); err == nil {
		t.Fatalf("expected error for passcode shorter than 4 runes")
	}
}
