// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CustomerTokenWithContactDetails represents class CustomerTokenWithContactDetails.
type CustomerTokenWithContactDetails struct {
	CustomerToken
	ContactDetails *ContactDetailsToken `json:"contactDetails,omitempty"`
}

// NewCustomerTokenWithContactDetails constructs a new CustomerTokenWithContactDetails instance.
func NewCustomerTokenWithContactDetails() *CustomerTokenWithContactDetails {
	return &CustomerTokenWithContactDetails{}
}
