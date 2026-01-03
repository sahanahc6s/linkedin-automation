package auth

import (
	"github.com/go-rod/rod"
)

type LinkedInAuthenticator struct {
	sessionPath string
}

func NewLinkedInAuthenticator(sessionPath string) *LinkedInAuthenticator {
	return &LinkedInAuthenticator{
		sessionPath: sessionPath,
	}
}

func (a *LinkedInAuthenticator) Authenticate(page *rod.Page) error {
	// Intentionally not automated
	// LinkedIn authentication may involve CAPTCHA / 2FA
	// This method assumes manual login if no session is found
	return ErrManualLoginRequired
}

func (a *LinkedInAuthenticator) SaveSession(page *rod.Page) error {
	// Stub: cookies/local storage would be persisted here
	return nil
}

func (a *LinkedInAuthenticator) LoadSession(page *rod.Page) (bool, error) {
	// Stub: cookies/local storage would be restored here
	return false, nil
}
