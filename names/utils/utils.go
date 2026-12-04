package utils

import (
	"strings"
)

// ToRFC5646 converts a language tag using underscores as separators to the RFC 5646 form by replacing all "_" with "-".
func ToRFC5646(ours string) string {

	theirs := strings.Replace(ours, "_", "-", -1)
	return theirs
}

// FromRFC5646 converts an RFC 5646 language tag to the underscore-separated form by replacing all "-" with "_".
func FromRFC5646(theirs string) string {

	ours := strings.Replace(theirs, "-", "_", -1)

	// this needs to account for `-x-FOO` private use subtags that are longer than 8 characters
	return ours
}
