package model

import "errors"

var ErrUserNameOrPasswordIncorrect = errors.New("username or password incorrect")
var ErrEmailAlreadyExists = errors.New("email already exists")
var ErrEmailCodeNotEqual = errors.New("email code not equal")
