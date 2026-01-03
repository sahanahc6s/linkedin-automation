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
	
	return ErrManualLoginRequired
}

func (a *LinkedInAuthenticator) SaveSession(page *rod.Page) error {
	return nil
}

func (a *LinkedInAuthenticator) LoadSession(page *rod.Page) (bool, error) {
	return false, nil
}
