// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// PersonalNameBase represents class PersonalNameBase.
type PersonalNameBase struct {
	FirstName     *string `json:"firstName,omitempty"`
	Surname       *string `json:"surname,omitempty"`
	SurnamePrefix *string `json:"surnamePrefix,omitempty"`
}

// NewPersonalNameBase constructs a new PersonalNameBase instance.
func NewPersonalNameBase() *PersonalNameBase {
	return &PersonalNameBase{}
}
