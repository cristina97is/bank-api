package validator

import (
	"errors"
	"net/mail"
	"unicode"
)

func Email(email string) error { _, err := mail.ParseAddress(email); return err }
func Password(password string) error {
	if len(password) < 8 {
		return errors.New("пароль должен быть не короче 8 символов")
	}
	hasDigit := false
	hasLetter := false
	for _, r := range password {
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		if unicode.IsLetter(r) {
			hasLetter = true
		}
	}
	if !hasDigit || !hasLetter {
		return errors.New("пароль должен содержать буквы и цифры")
	}
	return nil
}
func PositiveAmount(amount float64) error {
	if amount <= 0 {
		return errors.New("сумма должна быть больше 0")
	}
	return nil
}
