package utility

import "unicode"

func IsNull(s string) bool {
	return s == "" || IsBlank(s)
}

func IsBlank(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}
