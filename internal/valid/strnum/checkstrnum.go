package strnum

import "strings"

const (
	whitelist = "-+0123456789"
)

const (
	minus = "-"
	plus  = "+"
)

func CheckStrNum(num string) bool {

	for _, char := range num {

		if !strings.ContainsRune(whitelist, char) {
			return false
		}

	}

	return true

}

func IsNegativeNumber(num string) bool {

	firstChar := []byte(num)

	return strings.ContainsAny(minus, string(firstChar[0]))

}

func IsPositiveNumber(num string) bool {

	firstChar := []byte(num)

	return strings.ContainsAny(plus, string(firstChar[0]))

}
