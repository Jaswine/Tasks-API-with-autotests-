package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateTitle(t *testing.T) {
	tests := []struct {
		title   string
		wantErr error
	}{
		{"", ErrTitleEmpty},
		{"  ", ErrTitleEmpty},
		{"Hi", ErrTitleTooShort},
		{string(make([]byte, 256)), ErrTitleTooLong}, // 256 символов
		{"Valid title", nil},
	}

	for _, tt := range tests {
		err := ValidateTitle(tt.title)
		assert.Equal(t, tt.wantErr, err)
	}
}
