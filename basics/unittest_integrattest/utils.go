package utility

import (
	"errors"
	regex "regexp"
)

const EMAIL_REGEX_PATTERN = `.+@.+\..+`

func ValidateEmail(email string) (error, bool) {
	if email == "" {
		return errors.New("email is empty"), false
	}
	_, e := regex.Compile(EMAIL_REGEX_PATTERN)
	if e != nil {
		return errors.New("the pattern is not validate for an email"), false
	}
	result, _ := regex.Match(EMAIL_REGEX_PATTERN, []byte(email))
	if !result {
		return errors.New("the email is not valid"), result
	}
	return nil, true
}
