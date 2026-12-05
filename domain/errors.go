package domain

import (
	"app/data"
	"errors"
	"fmt"
)

var ValidationError = errors.New("Validation error")

var UserWithEmailExist = fmt.Errorf("%w: Email already registred", ValidationError)

var UserWithNameExist = fmt.Errorf("%w: Username already registred", ValidationError)

var FieldsAreEmpty = fmt.Errorf("%w: Fields are empty", ValidationError)

var EmailIsInvalid = fmt.Errorf("%w: Email is invalid", ValidationError)

var PasswordIsLong = fmt.Errorf("%w: Password is to long and must be <= %v", ValidationError, data.MAX_PASSWORD_LENGHT)

var PasswordIsInvalid = fmt.Errorf("%w: Пароль неправильный", ValidationError)


var UserNotFound = fmt.Errorf("%w: Такого пользователя нет", ValidationError)

var TitleIsEmpty = fmt.Errorf("%w: Title is empty", ValidationError)

var TitleIsLong = fmt.Errorf("%w: Title is to long and must be <= %v", ValidationError, data.MAX_BULLETIN_TITLE)

var DescriptionIsEmpty = fmt.Errorf("%w: Description is empty", ValidationError)

var DescriptionIsLong = fmt.Errorf("%w: Description is to long and must be <= %v", ValidationError, data.MAX_BULLETIN_DESCRIPTION)

var PriceIsInvalid = fmt.Errorf("%w: Price is invalid", ValidationError)

var CountIsInvalid = fmt.Errorf("%w: Count is invalid", ValidationError)

var BulletinNotFound = errors.New("Bulletin not found")

var BulletinAccessDenied = errors.New("Bulletin access denied")
