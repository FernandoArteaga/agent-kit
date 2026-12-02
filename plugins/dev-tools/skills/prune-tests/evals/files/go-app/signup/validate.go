package signup

import (
	"errors"
	"strings"
)

var (
	ErrEmail    = errors.New("invalid email")
	ErrPassword = errors.New("password too short")
)

const MinPasswordLen = 12

type Request struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Validate(r Request) error {
	at := strings.IndexByte(r.Email, '@')
	if at < 1 || at == len(r.Email)-1 {
		return ErrEmail
	}
	if len(r.Password) < MinPasswordLen {
		return ErrPassword
	}
	return nil
}
