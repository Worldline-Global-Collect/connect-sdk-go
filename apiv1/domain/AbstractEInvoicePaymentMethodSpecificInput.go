// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractEInvoicePaymentMethodSpecificInput represents class AbstractEInvoicePaymentMethodSpecificInput.
type AbstractEInvoicePaymentMethodSpecificInput struct {
	AbstractPaymentMethodSpecificInput
	RequiresApproval *bool `json:"requiresApproval,omitempty"`
}

// NewAbstractEInvoicePaymentMethodSpecificInput constructs a new AbstractEInvoicePaymentMethodSpecificInput instance.
func NewAbstractEInvoicePaymentMethodSpecificInput() *AbstractEInvoicePaymentMethodSpecificInput {
	return &AbstractEInvoicePaymentMethodSpecificInput{}
}
