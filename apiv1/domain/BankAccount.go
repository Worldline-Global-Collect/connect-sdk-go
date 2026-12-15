// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// BankAccount represents class BankAccount.
type BankAccount struct {
	AccountHolderName *string `json:"accountHolderName,omitempty"`
}

// NewBankAccount constructs a new BankAccount instance.
func NewBankAccount() *BankAccount {
	return &BankAccount{}
}
