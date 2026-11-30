package utils

import "strconv"

func StrToInt(str string) (int, error) {
	return strconv.Atoi(str)
}

func StrtoFloat(str string) (float64, error) {
	return strconv.ParseFloat(str, 10)
}
