// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RefundCardMethodSpecificOutput represents class RefundCardMethodSpecificOutput.
type RefundCardMethodSpecificOutput struct {
	RefundMethodSpecificOutput
	AuthorisationCode *string         `json:"authorisationCode,omitempty"`
	Card              *CardEssentials `json:"card,omitempty"`
}

// NewRefundCardMethodSpecificOutput constructs a new RefundCardMethodSpecificOutput instance.
func NewRefundCardMethodSpecificOutput() *RefundCardMethodSpecificOutput {
	return &RefundCardMethodSpecificOutput{}
}
