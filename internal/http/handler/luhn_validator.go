package handler

import (
	"gophemart/internal/helper"
	"reflect"

	"github.com/go-playground/validator/v10"
)

// Luhn валидатор по алгоритму луна
func Luhn(fl validator.FieldLevel) bool {
	field := fl.Field()
	if !field.IsValid() || field.Kind() != reflect.String {
		return false
	}

	return helper.LuhnCheck(field.String())
}
