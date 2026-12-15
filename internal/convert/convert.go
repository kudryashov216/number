package convert

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/kudryashov216/number/internal/flags"
	"github.com/kudryashov216/number/internal/valid"
)

const (
	decimal = 10
	minus   = "-"
	plus    = "+"
)

func StrNumToInt(num string) (int, error) {

	var (
		adder      int
		isNegative bool
		isPositive bool
	)

	isPositive = isPositiveNumber(num)
	isNegative = isNegativeNumber(num)

	if !valid.ValidValue(num, flags.StrNum) {
		errorText := fmt.Sprintf("number.StrNumToInt: pasring \"%s\": invalid syntax", num)
		return 0, errors.New(errorText)
	}

	lenNumStr := len(num)

	arrayBytes := []byte(num)

	for i, byte_ := range arrayBytes {

		if isNegative || isPositive && i == 0 {
			continue
		}

		byte_ <<= 4
		byte_ >>= 4

		result := int(byte_)

		adder = adder + (result * int(math.Pow(float64(decimal), float64(lenNumStr-(i+1)))))

	}

	if isNegative {
		adder *= -1
	}

	return adder, nil

}

func IntToStrNum(num int) string {

	return ""

}

func isNegativeNumber(num string) bool {

	firstChar := []byte(num)

	return strings.ContainsAny(minus, string(firstChar[0]))

}

func isPositiveNumber(num string) bool {

	firstChar := []byte(num)

	return strings.ContainsAny(plus, string(firstChar[0]))

}
