package tests

import (
	"bytes"
	"encoding/base32"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestTOTP_RFC6238Vectors runs the actual test vectors from RFC 6238
// Appendix B (all three hash algorithms), the strongest possible check
// that the implementation is correct: not "does it look plausible", but
// "does it match the spec's own worked examples exactly".
func TestTOTP_RFC6238Vectors(t *testing.T) {
	// RFC 6238 §Appendix B: ASCII secrets, repeated/truncated to the
	// length each hash's HMAC key uses.
	sha1Secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	sha256Secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890123456789012"))
	sha512Secret := base32.StdEncoding.EncodeToString([]byte("1234567890123456789012345678901234567890123456789012345678901234"))

	tests := []struct {
		name   string
		hash   string
		secret string
		at     int64
		want   string
	}{
		{"sha1 T=59", "sha1", sha1Secret, 59, "94287082"},
		{"sha1 T=1111111109", "sha1", sha1Secret, 1111111109, "07081804"},
		{"sha1 T=1234567890", "sha1", sha1Secret, 1234567890, "89005924"},
		{"sha256 T=59", "sha256", sha256Secret, 59, "46119246"},
		{"sha512 T=59", "sha512", sha512Secret, 59, "90693936"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := run(t, 5*time.Second, "totp", tc.secret,
				"--hash", tc.hash, "--digits", "8", "--at", strconv.FormatInt(tc.at, 10))

			if res.ExitCode != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
			}
			if !strings.HasPrefix(res.Stdout, tc.want+" ") {
				t.Errorf("stdout = %q, want it to start with %q (RFC 6238 Appendix B)", res.Stdout, tc.want)
			}
		})
	}
}

func TestTOTP_DefaultsAreSixDigitsSHA1(t *testing.T) {
	secret := base32.StdEncoding.EncodeToString([]byte("12345678901234567890"))
	res := run(t, 5*time.Second, "totp", secret, "--at", "59")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	// The 8-digit RFC vector for T=59/sha1 is 94287082; the default
	// 6-digit code is just that truncated to its last 6 digits.
	if !strings.HasPrefix(res.Stdout, "287082 ") {
		t.Errorf("stdout = %q, want it to start with %q", res.Stdout, "287082")
	}
}

func TestTOTP_TolerantSecretDecoding(t *testing.T) {
	canonical := run(t, 5*time.Second, "totp", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", "--at", "59")
	spaced := run(t, 5*time.Second, "totp", "gezd gnbv gy3t qojq gezd gnbv gy3t qojq", "--at", "59")

	if canonical.ExitCode != 0 || spaced.ExitCode != 0 {
		t.Fatalf("exit codes = %d, %d, want 0, 0", canonical.ExitCode, spaced.ExitCode)
	}
	if canonical.Stdout != spaced.Stdout {
		t.Errorf("canonical = %q, spaced/lowercase = %q, want them equal", canonical.Stdout, spaced.Stdout)
	}
}

func TestTOTP_JSONFormat(t *testing.T) {
	res := run(t, 5*time.Second, "totp", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", "--at", "59", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	var got struct {
		Code            string `json:"code"`
		ExpiresInSecond int64  `json:"expires_in_seconds"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout=%s", err, res.Stdout)
	}
	if got.Code != "287082" {
		t.Errorf("code = %q, want %q", got.Code, "287082")
	}
}

// TestTOTP_StdinBatchIsOneValidArray mirrors echo's contract: multiple
// secrets from stdin under --format json must produce one valid array,
// not one object per line.
func TestTOTP_StdinBatchIsOneValidArray(t *testing.T) {
	cmd := exec.Command(binPath, "totp", "--at", "59", "--format", "json")
	cmd.Stdin = strings.NewReader("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ\nGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli totp --format json (multi-secret stdin): %v (stderr=%s)", err, stderr.String())
	}

	var got []struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout=%s", err, stdout.String())
	}
	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(got), got)
	}
	for i, entry := range got {
		if entry.Code != "287082" {
			t.Errorf("entry %d: code = %q, want %q", i, entry.Code, "287082")
		}
	}
}

func TestTOTP_InvalidHashErrors(t *testing.T) {
	res := run(t, 5*time.Second, "totp", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", "--hash", "md5")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid hash (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid hash") {
		t.Errorf("stderr = %q, want it to mention the invalid hash", res.Stderr)
	}
}

func TestTOTP_InvalidSecretErrors(t *testing.T) {
	res := run(t, 5*time.Second, "totp", "not-valid-base32!!!")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid secret (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid secret") {
		t.Errorf("stderr = %q, want it to mention the invalid secret", res.Stderr)
	}
}

func TestTOTP_InvalidDigitsErrors(t *testing.T) {
	res := run(t, 5*time.Second, "totp", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", "--digits", "20")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for out-of-range digits (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid digits") {
		t.Errorf("stderr = %q, want it to mention the invalid digits value", res.Stderr)
	}
}
