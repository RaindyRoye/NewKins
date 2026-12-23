package engine

import (
	"crypto/md5" //nolint:gosec // MD5 matches production code's signature scheme (not used for security-critical hashing)
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gokins/core/utils"
)

// makeSign produces an MD5 signature identical to the production code path.
func makeSign(cmds, random, times, secret string) string {
	return utils.Md5String(cmds + random + times + secret)
}

// TestValidateHbtpAuth tests the pure authentication validation function
func TestValidateHbtpAuth(t *testing.T) {
	now := time.Now()
	validTimestamp := fmt.Sprintf("%d", now.Unix())
	validSecret := "test-secret"
	validCmd := "test-command"
	validRandom := "01234567890123456789" // 20 chars

	// Generate valid signature using the same algorithm as production
	validSign := makeSign(validCmd, validRandom, validTimestamp, validSecret)

	_ = md5.Sum //nolint:gosec // ensure crypto/md5 import is not flagged as unused

	tests := []struct {
		name        string
		cmds        string
		times       string
		random      string
		sign        string
		secret      string
		currentTime time.Time
		wantErr     bool
		errContains error
	}{
		{
			name:        "valid authentication",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now,
			wantErr:     false,
		},
		{
			name:        "empty command",
			cmds:        "",
			times:       validTimestamp,
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthParamEmpty,
		},
		{
			name:        "timestamp too short (<=5 chars)",
			cmds:        validCmd,
			times:       "12345",
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthParamEmpty,
		},
		{
			name:        "random too short (<20 chars)",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      "short",
			sign:        validSign,
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthParamEmpty,
		},
		{
			name:        "empty signature",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        "",
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthParamEmpty,
		},
		{
			name:        "signature mismatch",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        "wrong-signature",
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthSignatureMismatch,
		},
		{
			name:        "invalid timestamp format",
			cmds:        validCmd,
			times:       "not-a-number",
			random:      validRandom,
			sign:        makeSign(validCmd, validRandom, "not-a-number", validSecret),
			secret:      validSecret,
			currentTime: now,
			wantErr:     true,
			errContains: ErrAuthTimesInvalid,
		},
		{
			name:        "timestamp expired (too old)",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now.Add(AuthTimeWindow + time.Second),
			wantErr:     true,
			errContains: ErrAuthTimestampExpired,
		},
		{
			name:        "timestamp from future (beyond window)",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now.Add(-AuthTimeWindow - time.Second),
			wantErr:     true,
			errContains: ErrAuthTimestampExpired,
		},
		{
			name:        "timestamp within window (valid)",
			cmds:        validCmd,
			times:       validTimestamp,
			random:      validRandom,
			sign:        validSign,
			secret:      validSecret,
			currentTime: now.Add(AuthTimeWindow - 2*time.Second),
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHbtpAuth(tt.cmds, tt.times, tt.random, tt.sign, tt.secret, tt.currentTime)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateHbtpAuth() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil && tt.errContains != nil {
				if !errors.Is(err, tt.errContains) {
					t.Errorf("validateHbtpAuth() error = %v, want error wrapping %v", err, tt.errContains)
				}
			}
		})
	}
}

// TestAuthTimeWindowConstant verifies the time window is reasonable
func TestAuthTimeWindowConstant(t *testing.T) {
	if AuthTimeWindow < time.Minute {
		t.Errorf("AuthTimeWindow too small: %v", AuthTimeWindow)
	}
	if AuthTimeWindow > 10*time.Minute {
		t.Errorf("AuthTimeWindow too large: %v", AuthTimeWindow)
	}
}

// TestReplayAttackProtection verifies that requests with old timestamps are rejected
func TestReplayAttackProtection(t *testing.T) {
	secret := "test-secret"
	cmd := "build"
	random := "abcdefghijklmnopqrst" // 20 chars

	// Create a timestamp 10 minutes ago (beyond 5-minute window)
	oldTime := time.Now().Add(-10 * time.Minute)
	timestamp := fmt.Sprintf("%d", oldTime.Unix())
	signature := makeSign(cmd, random, timestamp, secret)

	err := validateHbtpAuth(cmd, timestamp, random, signature, secret, time.Now())
	if !errors.Is(err, ErrAuthTimestampExpired) {
		t.Errorf("expected ErrAuthTimestampExpired, got %v", err)
	}
}

// TestValidRecentRequest verifies that requests with recent timestamps are accepted
func TestValidRecentRequest(t *testing.T) {
	secret := "test-secret"
	cmd := "deploy"
	random := "xyz01234567890123456" // 20 chars

	// Create a timestamp 2 minutes ago (within 5-minute window)
	recentTime := time.Now().Add(-2 * time.Minute)
	timestamp := fmt.Sprintf("%d", recentTime.Unix())
	signature := makeSign(cmd, random, timestamp, secret)

	err := validateHbtpAuth(cmd, timestamp, random, signature, secret, time.Now())
	if err != nil {
		t.Errorf("expected no error for recent request, got %v", err)
	}
}

// TestSignatureTampering verifies that requests with invalid signatures are rejected
func TestSignatureTampering(t *testing.T) {
	secret := "secret-key"
	cmd := "execute"
	random := "12345678901234567890" // 20 chars
	timestamp := fmt.Sprintf("%d", time.Now().Unix())

	// Generate valid signature
	validSignature := makeSign(cmd, random, timestamp, secret)

	// Verify valid signature is accepted
	err := validateHbtpAuth(cmd, timestamp, random, validSignature, secret, time.Now())
	if err != nil {
		t.Errorf("expected no error for valid signature, got %v", err)
	}

	// Verify tampered signature is rejected
	tamperedSignature := "invalid-signature"
	err = validateHbtpAuth(cmd, timestamp, random, tamperedSignature, secret, time.Now())
	if !errors.Is(err, ErrAuthSignatureMismatch) {
		t.Errorf("expected ErrAuthSignatureMismatch, got %v", err)
	}
}

// TestEmptyParameters verifies all parameter validations
func TestEmptyParameters(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name   string
		cmds   string
		times  string
		random string
		sign   string
	}{
		{"empty command", "", "1234567890", "01234567890123456789", "sig"},
		{"empty timestamp", "cmd", "", "01234567890123456789", "sig"},
		{"short timestamp", "cmd", "12345", "01234567890123456789", "sig"},
		{"empty random", "cmd", "1234567890", "", "sig"},
		{"short random", "cmd", "1234567890", "short", "sig"},
		{"empty signature", "cmd", "1234567890", "01234567890123456789", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHbtpAuth(tt.cmds, tt.times, tt.random, tt.sign, "secret", now)
			if err == nil {
				t.Errorf("Expected error for %s", tt.name)
			}
		})
	}
}

// TestEdgeCases verifies boundary conditions
func TestEdgeCases(t *testing.T) {
	now := time.Now()
	secret := "test"

	t.Run("minimum valid timestamp length", func(t *testing.T) {
		cmd := "cmd"
		times := "123456"                // 6 chars (just above 5)
		random := "01234567890123456789" // 20 chars
		sign := makeSign(cmd, random, times, secret)

		// This should pass parameter validation but fail timestamp parsing
		err := validateHbtpAuth(cmd, times, random, sign, secret, now)
		if err == nil {
			t.Error("Expected error for invalid timestamp value")
		}
	})

	t.Run("exactly 19 char random (should fail)", func(t *testing.T) {
		cmd := "cmd"
		times := fmt.Sprintf("%d", now.Unix())
		random := "0123456789012345678" // 19 chars
		sign := makeSign(cmd, random, times, secret)

		err := validateHbtpAuth(cmd, times, random, sign, secret, now)
		if err == nil {
			t.Error("Expected error for 19-char random (minimum is 20)")
		}
	})

	t.Run("exactly 20 char random (should pass parameter check)", func(t *testing.T) {
		cmd := "cmd"
		times := fmt.Sprintf("%d", now.Unix())
		random := "01234567890123456789" // 20 chars
		sign := makeSign(cmd, random, times, secret)

		err := validateHbtpAuth(cmd, times, random, sign, secret, now)
		if err != nil {
			t.Errorf("Expected 20-char random to pass parameter validation, got: %v", err)
		}
	})
}
