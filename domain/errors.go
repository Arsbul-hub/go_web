package domain

import (
	"app/data"
	"errors"
	"fmt"
)

var ValidationError = errors.New("Validation error")

var UserWithEmailExist = fmt.Errorf("%w: Email already registred", ValidationError)

var PasswordIsLong = fmt.Errorf("%w: Password is to long and must be <= %v", ValidationError, data.MAX_PASSWORD_LENGHT)
