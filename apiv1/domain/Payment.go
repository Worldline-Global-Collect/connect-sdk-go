// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// Payment represents class Payment.
type Payment struct {
	AbstractOrderStatus
	HostedCheckoutSpecificOutput *HostedCheckoutSpecificOutput `json:"hostedCheckoutSpecificOutput,omitempty"`
	PaymentOutput                *PaymentOutput                `json:"paymentOutput,omitempty"`
	Status                       *string                       `json:"status,omitempty"`
	StatusOutput                 *PaymentStatusOutput          `json:"statusOutput,omitempty"`
}

// NewPayment constructs a new Payment instance.
func NewPayment() *Payment {
	return &Payment{}
}
