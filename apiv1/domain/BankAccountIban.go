// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// BankAccountIban represents class BankAccountIban.
type BankAccountIban struct {
	BankAccount
	Iban *string `json:"iban,omitempty"`
}

// NewBankAccountIban constructs a new BankAccountIban instance.
func NewBankAccountIban() *BankAccountIban {
	return &BankAccountIban{}
}
