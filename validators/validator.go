package validators

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// Compile once at package level, not on every call.
var emailRe = regexp.MustCompile(
	`^` +
		`[a-zA-Z]` + // local: first char is a letter
		`(?:[a-zA-Z0-9_+]|\.[a-zA-Z0-9_+])+` + // local: 1+ chars; dots only before a valid char
		`@` +
		`(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?\.)+` + // domain labels: no edge hyphens, each ends with "."
		`[a-zA-Z]{2,}` + // TLD: 2+ letters
		`$`,
)

// Simple validation functions
// Capitalized name = exported (visible from other packages) -- public
func IsValidEmail(email string) bool {
	return emailRe.MatchString(email)
}

// NOTE VP 2026.11.27.: seems like no lambda functions in Go -->
func IsValidName(name string) bool {
	return utf8.RuneCountInString(name) > 2
}

// func name starting with capital letter --> exported, counts as "public"
// func name starting lowercase --> "private"
func ValidateAll(name string, email string) bool {
	// return IsValidName(name) && IsValidEmail(email)
	return validateAll_Closures(name, email)
}

// validateAll_Closures uses closures to avoid evaluating all checks if one fails
func validateAll_Closures(name string, email string) bool {
	return allOK(
		func() bool { return IsValidName(name) },
		func() bool { return IsValidEmail(email) },
	)
}

func allOK(checks ...func() bool) bool {
	for _, check_i := range checks {
		if !check_i() {
			return false
		}
	}
	return true
}

// More advanced validation scheme:
type rule struct {
	field    string
	validate func() bool
}

func validate(rules ...rule) error {
	var errs []error
	for _, rule := range rules {
		if !rule.validate() {
			errs = append(errs, fmt.Errorf("invalid %s", rule.field))
		}
	}
	return errors.Join(errs...) // nil if errs is empty
}

func ValidateAll_Advanced(name string, email string) error {
	return validate(
		rule{"name", func() bool { return IsValidName(name) }},
		rule{"email", func() bool { return IsValidEmail(email) }},
	)
}
