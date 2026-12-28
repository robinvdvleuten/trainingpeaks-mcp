package oauth

import (
	"testing"
	"time"
)

func TestPasswordChecker_DelaysOnWrongPassword(t *testing.T) {
	old := failedLoginDelay
	failedLoginDelay = 25 * time.Millisecond
	t.Cleanup(func() { failedLoginDelay = old })

	checker := newPasswordChecker("correct-horse")

	if !checker.verify("correct-horse") {
		t.Fatal("expected correct password to verify")
	}

	start := time.Now()
	if checker.verify("wrong") {
		t.Fatal("expected wrong password to fail")
	}
	if elapsed := time.Since(start); elapsed < 20*time.Millisecond {
		t.Fatalf("expected failed login delay, got %v", elapsed)
	}
}
