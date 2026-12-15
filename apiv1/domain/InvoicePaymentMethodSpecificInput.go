// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// InvoicePaymentMethodSpecificInput represents class InvoicePaymentMethodSpecificInput.
type InvoicePaymentMethodSpecificInput struct {
	AbstractPaymentMethodSpecificInput
	AdditionalReference *string `json:"additionalReference,omitempty"`
}

// NewInvoicePaymentMethodSpecificInput constructs a new InvoicePaymentMethodSpecificInput instance.
func NewInvoicePaymentMethodSpecificInput() *InvoicePaymentMethodSpecificInput {
	return &InvoicePaymentMethodSpecificInput{}
}
