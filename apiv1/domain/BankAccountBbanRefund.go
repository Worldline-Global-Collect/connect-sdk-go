// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// BankAccountBbanRefund represents class BankAccountBbanRefund.
type BankAccountBbanRefund struct {
	BankAccountBban
	BankCity       *string `json:"bankCity,omitempty"`
	PatronymicName *string `json:"patronymicName,omitempty"`
	SwiftCode      *string `json:"swiftCode,omitempty"`
}

// NewBankAccountBbanRefund constructs a new BankAccountBbanRefund instance.
func NewBankAccountBbanRefund() *BankAccountBbanRefund {
	return &BankAccountBbanRefund{}
}
