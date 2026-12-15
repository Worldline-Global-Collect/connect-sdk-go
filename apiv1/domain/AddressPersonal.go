// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AddressPersonal represents class AddressPersonal.
type AddressPersonal struct {
	Address
	Name *PersonalName `json:"name,omitempty"`
}

// NewAddressPersonal constructs a new AddressPersonal instance.
func NewAddressPersonal() *AddressPersonal {
	return &AddressPersonal{}
}
