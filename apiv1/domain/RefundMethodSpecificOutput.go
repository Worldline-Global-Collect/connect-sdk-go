// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RefundMethodSpecificOutput represents class RefundMethodSpecificOutput.
type RefundMethodSpecificOutput struct {
	RefundProductID     *int32 `json:"refundProductId,omitempty"`
	TotalAmountPaid     *int64 `json:"totalAmountPaid,omitempty"`
	TotalAmountRefunded *int64 `json:"totalAmountRefunded,omitempty"`
}

// NewRefundMethodSpecificOutput constructs a new RefundMethodSpecificOutput instance.
func NewRefundMethodSpecificOutput() *RefundMethodSpecificOutput {
	return &RefundMethodSpecificOutput{}
}
