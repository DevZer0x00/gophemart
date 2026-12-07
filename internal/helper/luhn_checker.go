package helper

import (
	"strconv"
	"unicode"
)

func LuhnCheck(number string) bool {
	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		r := rune(number[i])
		if !unicode.IsDigit(r) {
			return false
		}

		digit, err := strconv.Atoi(string(r))
		if err != nil {
			return false
		}

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9 // Эквивалентно сложению цифр двузначного числа (например, 16 -> 1+6 = 7)
			}
		}

		sum += digit
		double = !double
	}

	return sum%10 == 0
}
