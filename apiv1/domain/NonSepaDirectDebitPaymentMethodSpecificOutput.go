// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// NonSepaDirectDebitPaymentMethodSpecificOutput represents class NonSepaDirectDebitPaymentMethodSpecificOutput.
type NonSepaDirectDebitPaymentMethodSpecificOutput struct {
	AbstractPaymentMethodSpecificOutput
	FraudResults *FraudResults `json:"fraudResults,omitempty"`
}

// NewNonSepaDirectDebitPaymentMethodSpecificOutput constructs a new NonSepaDirectDebitPaymentMethodSpecificOutput instance.
func NewNonSepaDirectDebitPaymentMethodSpecificOutput() *NonSepaDirectDebitPaymentMethodSpecificOutput {
	return &NonSepaDirectDebitPaymentMethodSpecificOutput{}
}
