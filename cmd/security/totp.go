package security

import (
	"fmt"
	"strings"
	"time"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/arashrasoulzadeh/xli/internal/totp"
	"github.com/spf13/cobra"
)

// NewTOTPCmd builds the "totp" command: generates the current RFC 6238
// time-based one-time password for a base32-encoded secret, given as
// an argument or read from stdin (one secret per line, like
// `xli echo` — so `cat secrets.txt | xli totp` batch-generates a code
// per account).
func NewTOTPCmd() *cobra.Command {
	cmd := cli.NewLeafCmd("totp [secret]", "generate a TOTP code for a base32 secret", runTOTP)
	cmd.Flags().String("hash", string(totp.SHA1), fmt.Sprintf("HMAC hash algorithm: %s", strings.Join(totp.Names(), "|")))
	cmd.Flags().Int("digits", 6, "number of digits in the generated code")
	cmd.Flags().Duration("period", 30*time.Second, "time step between codes")
	cmd.Flags().Int64("at", 0, "unix timestamp to generate the code for (default: now)")
	return cmd
}

// totpResult is totp's "main function response" for a single secret.
type totpResult struct {
	Code            string `json:"code" yaml:"code"`
	ExpiresInSecond int64  `json:"expires_in_seconds" yaml:"expires_in_seconds"`
}

func (r totpResult) String() string {
	return fmt.Sprintf("%s (expires in %ds)", r.Code, r.ExpiresInSecond)
}

// totpResults is every code generated from stdin, reported as one
// result — the same "one valid document, not NDJSON" reasoning
// echoResults uses for --format json/yaml.
type totpResults []totpResult

func (r totpResults) String() string {
	lines := make([]string, len(r))
	for i, res := range r {
		lines[i] = res.String()
	}
	return strings.Join(lines, "\n")
}

func runTOTP(cmd *cobra.Command, args []string) error {
	opts, err := totpOptions(cmd)
	if err != nil {
		return err
	}

	at := time.Now()
	if unix := cli.Int64(cmd, "at"); unix != 0 {
		at = time.Unix(unix, 0).UTC()
	}

	generate := func(secret string) (totpResult, error) {
		code, err := totp.Generate(secret, at, opts)
		if err != nil {
			return totpResult{}, cli.InvalidArg("secret", secret, err)
		}
		return totpResult{Code: code, ExpiresInSecond: int64(opts.TimeRemaining(at).Seconds())}, nil
	}

	if text := strings.Join(args, ""); text != "" {
		result, err := generate(text)
		if err != nil {
			return err
		}
		return output.Print(cmd, result)
	}

	format, err := output.FromCommand(cmd)
	if err != nil {
		return err
	}

	// json/yaml must each be one complete, valid document, so every
	// secret needs collecting before rendering anything — see
	// cmd/pipe/echo.go's runEcho for the identical reasoning.
	if format == output.JSON || format == output.YAML {
		secrets, err := cli.CollectLines(cmd, args)
		if err != nil {
			return err
		}
		results := make(totpResults, len(secrets))
		for i, secret := range secrets {
			results[i], err = generate(secret)
			if err != nil {
				return err
			}
		}
		return output.NewPrinter(cmd.OutOrStdout(), format).Print(results)
	}

	return cli.PipeInput(cmd, args, func(secret string) error {
		result, err := generate(secret)
		if err != nil {
			return err
		}
		return output.Print(cmd, result)
	})
}

func totpOptions(cmd *cobra.Command) (totp.Options, error) {
	hash := totp.Hash(cli.String(cmd, "hash"))
	if !hash.Valid() {
		return totp.Options{}, cli.InvalidArg("hash", string(hash), fmt.Errorf("want one of %s", strings.Join(totp.Names(), ", ")))
	}

	digits := cli.Int(cmd, "digits")
	if digits < 1 || digits > 10 {
		return totp.Options{}, cli.InvalidArg("digits", fmt.Sprint(digits), fmt.Errorf("want a value between 1 and 10"))
	}

	return totp.Options{
		Hash:   hash,
		Period: cli.Duration(cmd, "period"),
		Digits: digits,
	}, nil
}
