// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CustomerToken represents class CustomerToken.
type CustomerToken struct {
	CustomerBase
	BillingAddress      *Address                  `json:"billingAddress,omitempty"`
	PersonalInformation *PersonalInformationToken `json:"personalInformation,omitempty"`
}

// NewCustomerToken constructs a new CustomerToken instance.
func NewCustomerToken() *CustomerToken {
	return &CustomerToken{}
}
