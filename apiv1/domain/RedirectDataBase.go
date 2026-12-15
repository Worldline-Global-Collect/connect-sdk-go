// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RedirectDataBase represents class RedirectDataBase.
type RedirectDataBase struct {
	RETURNMAC   *string `json:"RETURNMAC,omitempty"`
	RedirectURL *string `json:"redirectURL,omitempty"`
}

// NewRedirectDataBase constructs a new RedirectDataBase instance.
func NewRedirectDataBase() *RedirectDataBase {
	return &RedirectDataBase{}
}
