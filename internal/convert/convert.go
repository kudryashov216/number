package convert

import (
	"errors"
	"fmt"
	"math"

	"github.com/kudryashov216/number/internal/constants"
	"github.com/kudryashov216/number/internal/flags"
	"github.com/kudryashov216/number/internal/valid"
	"github.com/kudryashov216/number/internal/valid/strnum"
)

const (
	decimal = 10
)

func StrNumToInt(num string) (int, error) {

	var (
		adder      int64
		isNegative bool
		isPositive bool
	)

	isPositive = strnum.IsPositiveNumber(num)
	isNegative = strnum.IsNegativeNumber(num)

	if !valid.ValidValue(num, flags.StrNum) {
		errorText := fmt.Sprintf("number.StrNumToInt: pasring \"%s\": invalid syntax", num)
		return 0, errors.New(errorText)
	}

	lenNumStr := len(num)

	arrayBytes := []byte(num)

	for i, byte_ := range arrayBytes {

		if (isNegative || isPositive) && i == 0 {
			continue
		}

		byte_ <<= 4
		byte_ >>= 4

		result := int64(byte_)

		adder = adder + (result * int64(math.Pow(decimal, float64(lenNumStr-(i+1)))))

	}

	if isNegative {
		adder *= -1
	}

	if int(adder) > 1<<(constants.IntSize-1)-1 || int(adder) < -1<<(constants.IntSize-1) {
		return 0, fmt.Errorf("number.StrNumToInt: %q overflows int", num)
	}

	return int(adder), nil

}

func IntToStrNum(num int) string {

	result := num

	for result > 0 {
		result = num % decimal
		num = num / decimal
		fmt.Println(result)
	}

	return ""

}
