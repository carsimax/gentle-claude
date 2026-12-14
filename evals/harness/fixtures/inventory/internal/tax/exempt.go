package tax

import (
	"regexp"
	"strings"
)

var certificatePattern = regexp.MustCompile(`^EX-[A-Z0-9]{8}$`)

// ValidCertificate reports whether s looks like a resale exemption certificate.
func ValidCertificate(s string) bool {
	return certificatePattern.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}
