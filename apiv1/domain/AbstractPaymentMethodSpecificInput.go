// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractPaymentMethodSpecificInput represents class AbstractPaymentMethodSpecificInput.
type AbstractPaymentMethodSpecificInput struct {
	PaymentProductID *int32 `json:"paymentProductId,omitempty"`
}

// NewAbstractPaymentMethodSpecificInput constructs a new AbstractPaymentMethodSpecificInput instance.
func NewAbstractPaymentMethodSpecificInput() *AbstractPaymentMethodSpecificInput {
	return &AbstractPaymentMethodSpecificInput{}
}
