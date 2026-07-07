package checker

import (
	"fmt"
	"net"
	"net/url"
)

// NormalizeDest validates dest as an IP or URL, adding an https:// scheme
// to bare hostnames.
func NormalizeDest(dest string) (string, error) {
	if net.ParseIP(dest) != nil {
		return dest, nil
	}

	if u, err := url.ParseRequestURI(dest); err == nil && u.Scheme != "" && u.Host != "" {
		return dest, nil
	}

	withScheme := "https://" + dest
	u, err := url.ParseRequestURI(withScheme)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("not a valid IP or URL: %s", dest)
	}
	return withScheme, nil
}
