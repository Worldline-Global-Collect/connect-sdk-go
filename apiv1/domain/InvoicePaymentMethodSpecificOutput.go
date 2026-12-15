// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// InvoicePaymentMethodSpecificOutput represents class InvoicePaymentMethodSpecificOutput.
type InvoicePaymentMethodSpecificOutput struct {
	AbstractPaymentMethodSpecificOutput
	FraudResults *FraudResults `json:"fraudResults,omitempty"`
}

// NewInvoicePaymentMethodSpecificOutput constructs a new InvoicePaymentMethodSpecificOutput instance.
func NewInvoicePaymentMethodSpecificOutput() *InvoicePaymentMethodSpecificOutput {
	return &InvoicePaymentMethodSpecificOutput{}
}
