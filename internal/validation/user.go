package validation

import (
	"regexp"
)

// Make sure user name is valid
func ValidateUser(user string) bool {
	if len(user) < 1 {
		return false
	}

	pattern := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

	return pattern.MatchString(user)
}
