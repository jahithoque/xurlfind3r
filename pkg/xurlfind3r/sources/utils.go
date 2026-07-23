package sources

import (
	"net/mail"
	"net/url"
	"strings"

	hqurl "github.com/hueristiq/hqgoutils/url"
)

func IsValid(URL string) (isValid bool) {
	var err error

	_, err = hqurl.Parse(URL)
	if err != nil {
		return
	}

	_, err = mail.ParseAddress(URL)
	if err == nil {
		return
	}

	isValid = true

	return
}

func IsInScope(URL, domain string, includeSubdomains bool) (isInScope bool) {
	parsedURL, err := hqurl.Parse(URL)
	if err != nil {
		return
	}

	if !includeSubdomains &&
		parsedURL.Domain != domain &&
		parsedURL.Domain != "www."+domain {
		return
	}

	isInScope = true

	return
}

// NormalizeForDedup returns a canonical form of rawURL suitable for use as a
// dedup key: lowercased host, default ports (:80 on http, :443 on https)
// stripped, and a lone trailing slash on the path dropped. It intentionally
// leaves rawURL's original casing/formatting untouched for display; only the
// value returned here is meant to be compared/used as a map key.
func NormalizeForDedup(rawURL string) (normalized string) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return strings.ToLower(rawURL)
	}

	host := strings.ToLower(parsed.Host)

	switch {
	case parsed.Scheme == "http" && strings.HasSuffix(host, ":80"):
		host = strings.TrimSuffix(host, ":80")
	case parsed.Scheme == "https" && strings.HasSuffix(host, ":443"):
		host = strings.TrimSuffix(host, ":443")
	}

	parsed.Host = host

	if len(parsed.Path) > 1 && strings.HasSuffix(parsed.Path, "/") {
		parsed.Path = strings.TrimSuffix(parsed.Path, "/")
	}

	return parsed.String()
}
