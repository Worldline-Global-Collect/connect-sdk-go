// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// Customer represents class Customer.
type Customer struct {
	CustomerBase
	Account             *CustomerAccount     `json:"account,omitempty"`
	AccountType         *string              `json:"accountType,omitempty"`
	BillingAddress      *Address             `json:"billingAddress,omitempty"`
	ContactDetails      *ContactDetails      `json:"contactDetails,omitempty"`
	Device              *CustomerDevice      `json:"device,omitempty"`
	FiscalNumber        *string              `json:"fiscalNumber,omitempty"`
	IsCompany           *bool                `json:"isCompany,omitempty"`
	IsPreviousCustomer  *bool                `json:"isPreviousCustomer,omitempty"`
	Locale              *string              `json:"locale,omitempty"`
	PersonalInformation *PersonalInformation `json:"personalInformation,omitempty"`
	// Deprecated: Use Order.shipping.address instead
	ShippingAddress     *AddressPersonal     `json:"shippingAddress,omitempty"`
}

// NewCustomer constructs a new Customer instance.
func NewCustomer() *Customer {
	return &Customer{}
}
