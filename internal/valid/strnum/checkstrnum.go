package strnum

import "strings"

const (
	whitelist = "-+0123456789"
)

func CheckStrNum(num string) bool {

	for _, char := range num {

		if !strings.ContainsRune(whitelist, char) {
			return false
		}

	}

	return true

}
