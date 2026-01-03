package auth

import (
	"errors"

	"github.com/go-rod/rod"
)

var ErrManualLoginRequired = errors.New("manual login required")

type Authenticator interface {
	Authenticate(page *rod.Page) error
	SaveSession(page *rod.Page) error
	LoadSession(page *rod.Page) (bool, error)
}
