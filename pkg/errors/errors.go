package customerrors

import "errors"

var UserNotFoundError = errors.New("user not found")
var UserAlreadyExistError = errors.New("user already exist")
var EmailValidationError = errors.New("email is invalid")
