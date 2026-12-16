package number

import (
	"github.com/kudryashov216/number/internal/convert"
)

func StrNumToInt(num string) (int, error) {

	return convert.StrNumToInt(num)

}

func IntToStrNum(num int) string {

	return convert.IntToStrNum(num)

}
