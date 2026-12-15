package main

import (
	"fmt"
	"strconv"

	"github.com/kudryashov216/number"
)

func main() {

	var (
		numberStr1532 = "-12061812"
	)

	fmt.Println(number.StrNumToInt(numberStr1532))

	fmt.Println(strconv.Atoi(numberStr1532))

}
