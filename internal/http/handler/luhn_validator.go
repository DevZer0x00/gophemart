package handler

import (
	"reflect"
	"strconv"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// Luhn валидатор по алгоритму луна
func Luhn(fl validator.FieldLevel) bool {
	field := fl.Field()
	if !field.IsValid() || field.Kind() != reflect.String {
		return false
	}

	number := field.String()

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
