// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CashPaymentMethodSpecificOutput represents class CashPaymentMethodSpecificOutput.
type CashPaymentMethodSpecificOutput struct {
	AbstractPaymentMethodSpecificOutput
	FraudResults *FraudResults `json:"fraudResults,omitempty"`
}

// NewCashPaymentMethodSpecificOutput constructs a new CashPaymentMethodSpecificOutput instance.
func NewCashPaymentMethodSpecificOutput() *CashPaymentMethodSpecificOutput {
	return &CashPaymentMethodSpecificOutput{}
}
