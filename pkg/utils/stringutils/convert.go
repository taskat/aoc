package stringutils

import (
	"fmt"
	"strconv"
)

// Atoi converts a string to an integer
// If the string cannot be converted, it panics
func Atoi(s string) int {
	result, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return result
}

// Itoa converts an integer to a string
func Itoa(i int) string {
	return strconv.Itoa(i)
}

// RuneToInt converts a rune to an integer
// If the rune is not a digit, it panics
func RuneToInt(r rune) int {
	if !IsDigit(r) {
		panic("Rune is not a digit")
	}
	return int(r - '0')
}

// Sscanf scans the string and parses into the format string
// If there are any errors, it panics
func Sscanf(s, format string, args ...any) {
	_, err := fmt.Sscanf(s, format, args...)
	if err != nil {
		panic(err)
	}
}

// StringToBool converts a string to a boolean
// If the string cannot be converted, it panics
func StringToBool(s string) bool {
	result, err := strconv.ParseBool(s)
	if err != nil {
		panic(err)
	}
	return result
}
