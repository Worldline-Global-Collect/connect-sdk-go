// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RedirectPaymentMethodSpecificInputBase represents class RedirectPaymentMethodSpecificInputBase.
type RedirectPaymentMethodSpecificInputBase struct {
	AbstractRedirectPaymentMethodSpecificInput
	PaymentProduct4101SpecificInput *RedirectPaymentProduct4101SpecificInputBase `json:"paymentProduct4101SpecificInput,omitempty"`
	PaymentProduct838SpecificInput  *RedirectPaymentProduct838SpecificInputBase  `json:"paymentProduct838SpecificInput,omitempty"`
	PaymentProduct840SpecificInput  *RedirectPaymentProduct840SpecificInputBase  `json:"paymentProduct840SpecificInput,omitempty"`
}

// NewRedirectPaymentMethodSpecificInputBase constructs a new RedirectPaymentMethodSpecificInputBase instance.
func NewRedirectPaymentMethodSpecificInputBase() *RedirectPaymentMethodSpecificInputBase {
	return &RedirectPaymentMethodSpecificInputBase{}
}
