// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CardPaymentMethodSpecificInputBase represents class CardPaymentMethodSpecificInputBase.
type CardPaymentMethodSpecificInputBase struct {
	AbstractCardPaymentMethodSpecificInput
	ThreeDSecure *ThreeDSecureBase `json:"threeDSecure,omitempty"`
}

// NewCardPaymentMethodSpecificInputBase constructs a new CardPaymentMethodSpecificInputBase instance.
func NewCardPaymentMethodSpecificInputBase() *CardPaymentMethodSpecificInputBase {
	return &CardPaymentMethodSpecificInputBase{}
}
