// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RefundEWalletMethodSpecificOutput represents class RefundEWalletMethodSpecificOutput.
type RefundEWalletMethodSpecificOutput struct {
	RefundMethodSpecificOutput
	PaymentProduct840SpecificOutput *RefundPaymentProduct840SpecificOutput `json:"paymentProduct840SpecificOutput,omitempty"`
}

// NewRefundEWalletMethodSpecificOutput constructs a new RefundEWalletMethodSpecificOutput instance.
func NewRefundEWalletMethodSpecificOutput() *RefundEWalletMethodSpecificOutput {
	return &RefundEWalletMethodSpecificOutput{}
}
