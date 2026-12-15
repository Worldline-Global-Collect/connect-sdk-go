// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractBankTransferPaymentMethodSpecificInput represents class AbstractBankTransferPaymentMethodSpecificInput.
type AbstractBankTransferPaymentMethodSpecificInput struct {
	AbstractPaymentMethodSpecificInput
	AdditionalReference *string `json:"additionalReference,omitempty"`
}

// NewAbstractBankTransferPaymentMethodSpecificInput constructs a new AbstractBankTransferPaymentMethodSpecificInput instance.
func NewAbstractBankTransferPaymentMethodSpecificInput() *AbstractBankTransferPaymentMethodSpecificInput {
	return &AbstractBankTransferPaymentMethodSpecificInput{}
}
