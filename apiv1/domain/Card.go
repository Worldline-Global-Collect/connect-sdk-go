// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// Card represents class Card.
type Card struct {
	CardWithoutCvv
	Cvv        *string `json:"cvv,omitempty"`
	PartialPin *string `json:"partialPin,omitempty"`
}

// NewCard constructs a new Card instance.
func NewCard() *Card {
	return &Card{}
}
