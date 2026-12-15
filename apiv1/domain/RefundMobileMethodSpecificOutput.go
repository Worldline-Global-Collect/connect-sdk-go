// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RefundMobileMethodSpecificOutput represents class RefundMobileMethodSpecificOutput.
type RefundMobileMethodSpecificOutput struct {
	RefundMethodSpecificOutput
	Network *string `json:"network,omitempty"`
}

// NewRefundMobileMethodSpecificOutput constructs a new RefundMobileMethodSpecificOutput instance.
func NewRefundMobileMethodSpecificOutput() *RefundMobileMethodSpecificOutput {
	return &RefundMobileMethodSpecificOutput{}
}
