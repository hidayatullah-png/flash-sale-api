package service

import (
	"strings"
	"unicode"
)

// Aturan validasi register dipusatkan di sini supaya tidak ada dua sumber
// aturan yang berbeda antara tag validator dan pengecekan manual.
const minPasswordLength = 8

func checkPasswordStrength(password string) string {
	if len(password) < minPasswordLength {
		return "minimal 8 karakter"
	}

	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}

	if !hasLetter || !hasDigit {
		return "harus memuat huruf dan angka"
	}

	weak := map[string]bool{
		"password123": true,
		"12345678":    true,
		"qwerty123":   true,
		"admin123":    true,
	}
	if weak[strings.ToLower(password)] {
		return "password terlalu lemah"
	}

	return ""
}
