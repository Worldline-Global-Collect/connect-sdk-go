// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// BankDetails represents class BankDetails.
type BankDetails struct {
	BankAccountBban *BankAccountBban `json:"bankAccountBban,omitempty"`
	BankAccountIban *BankAccountIban `json:"bankAccountIban,omitempty"`
}

// NewBankDetails constructs a new BankDetails instance.
func NewBankDetails() *BankDetails {
	return &BankDetails{}
}
