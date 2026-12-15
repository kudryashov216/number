package valid

import (
	"github.com/kudryashov216/number/internal/flags"
	"github.com/kudryashov216/number/internal/types"
	"github.com/kudryashov216/number/internal/valid/strnum"
)

func ValidValue(value any, flag types.Flag) bool {

	switch flag {
	case flags.StrNum:
		return strnum.CheckStrNum(value.(string))
	default:
		return false
	}

}
