// Package totp implements RFC 6238 time-based one-time passwords using
// only the standard library — the algorithm is a straightforward
// HMAC-truncation, not something that justifies an external dependency.
package totp

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"strings"
	"time"
)

// Hash selects the HMAC hash algorithm underlying the TOTP calculation.
// RFC 6238 defines all three; SHA1 is the default nearly every
// authenticator app (and RFC 4226, which TOTP builds on) assumes.
type Hash string

const (
	SHA1   Hash = "sha1"
	SHA256 Hash = "sha256"
	SHA512 Hash = "sha512"
)

func (h Hash) new() func() hash.Hash {
	switch h {
	case SHA256:
		return sha256.New
	case SHA512:
		return sha512.New
	default:
		return sha1.New
	}
}

// Valid reports whether h is a recognized hash algorithm.
func (h Hash) Valid() bool {
	switch h {
	case SHA1, SHA256, SHA512:
		return true
	default:
		return false
	}
}

// Names returns the recognized hash algorithm names.
func Names() []string { return []string{string(SHA1), string(SHA256), string(SHA512)} }

// Options configures TOTP generation. The zero value is not usable
// directly — pass it through withDefaults (Generate and TimeRemaining
// both do this already) to get RFC 6238's defaults: SHA1, a 30s period,
// 6 digits.
type Options struct {
	Hash   Hash
	Period time.Duration
	Digits int
}

func (o Options) withDefaults() Options {
	if o.Hash == "" {
		o.Hash = SHA1
	}
	if o.Period <= 0 {
		o.Period = 30 * time.Second
	}
	if o.Digits <= 0 {
		o.Digits = 6
	}
	return o
}

// Generate computes the TOTP code for secret — a base32-encoded shared
// key, the format authenticator apps use — at time t.
func Generate(secret string, t time.Time, opts Options) (string, error) {
	opts = opts.withDefaults()

	key, err := decodeSecret(secret)
	if err != nil {
		return "", fmt.Errorf("decode secret: %w", err)
	}

	counter := uint64(t.Unix()) / uint64(opts.Period.Seconds())

	var counterBytes [8]byte
	binary.BigEndian.PutUint64(counterBytes[:], counter)

	mac := hmac.New(opts.Hash.new(), key)
	mac.Write(counterBytes[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	truncated := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	mod := uint32(1)
	for range opts.Digits {
		mod *= 10
	}
	code := truncated % mod

	return fmt.Sprintf("%0*d", opts.Digits, code), nil
}

// TimeRemaining returns how long until the code Generate(secret, t,
// opts) would return expires and a new one starts.
func (o Options) TimeRemaining(t time.Time) time.Duration {
	o = o.withDefaults()
	elapsed := t.Unix() % int64(o.Period.Seconds())
	return o.Period - time.Duration(elapsed)*time.Second
}

// decodeSecret decodes a base32 TOTP secret, tolerating the common
// variations real-world secrets come in: missing padding, lowercase
// letters, and stray whitespace (some authenticator setup pages
// display secrets space-separated every 4 characters).
func decodeSecret(secret string) ([]byte, error) {
	clean := strings.ToUpper(strings.Join(strings.Fields(secret), ""))
	clean = strings.TrimRight(clean, "=")
	return base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
}
