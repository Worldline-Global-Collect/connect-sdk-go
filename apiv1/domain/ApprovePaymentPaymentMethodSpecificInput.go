// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// ApprovePaymentPaymentMethodSpecificInput represents class ApprovePaymentPaymentMethodSpecificInput.
type ApprovePaymentPaymentMethodSpecificInput struct {
	DateCollect *string `json:"dateCollect,omitempty"`
	Token       *string `json:"token,omitempty"`
}

// NewApprovePaymentPaymentMethodSpecificInput constructs a new ApprovePaymentPaymentMethodSpecificInput instance.
func NewApprovePaymentPaymentMethodSpecificInput() *ApprovePaymentPaymentMethodSpecificInput {
	return &ApprovePaymentPaymentMethodSpecificInput{}
}
