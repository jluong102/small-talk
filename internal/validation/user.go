package validation

import (
	"regexp"
)

// Make sure user name is valid
func validateUser(user string) bool {
	pattern := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

	return pattern.MatchString(user)
}
