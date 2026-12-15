// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// PaymentStatusOutput represents class PaymentStatusOutput.
type PaymentStatusOutput struct {
	OrderStatusOutput
	IsAuthorized       *bool   `json:"isAuthorized,omitempty"`
	IsRefundable       *bool   `json:"isRefundable,omitempty"`
	ThreeDSecureStatus *string `json:"threeDSecureStatus,omitempty"`
}

// NewPaymentStatusOutput constructs a new PaymentStatusOutput instance.
func NewPaymentStatusOutput() *PaymentStatusOutput {
	return &PaymentStatusOutput{}
}
