package utils

import (
	"strconv"
)

func StrToUint(str string) (uint, error) {
	val, err := strconv.ParseUint(str, 10, 32)
	return uint(val), err
}
