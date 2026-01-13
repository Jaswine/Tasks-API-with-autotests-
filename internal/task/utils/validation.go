package utils

import (
	"errors"
	"strings"
)

var (
	ErrTitleEmpty    = errors.New("Title is empty")
	ErrTitleTooShort = errors.New("Title is too short")
	ErrTitleTooLong  = errors.New("Title is too long")
)

// ValidateTitle проверяет title задачи и возвращает ошибку, если что-то не так
func ValidateTitle(title string) error {
	trimmed := strings.TrimSpace(title)

	if trimmed == "" {
		return ErrTitleEmpty
	}
	if len(trimmed) < 3 {
		return ErrTitleTooShort
	}
	if len(trimmed) > 255 {
		return ErrTitleTooLong
	}
	return nil
}
