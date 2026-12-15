// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractRedirectPaymentMethodSpecificInput represents class AbstractRedirectPaymentMethodSpecificInput.
type AbstractRedirectPaymentMethodSpecificInput struct {
	AbstractPaymentMethodSpecificInput
	ExpirationPeriod                  *int32  `json:"expirationPeriod,omitempty"`
	RecurringPaymentSequenceIndicator *string `json:"recurringPaymentSequenceIndicator,omitempty"`
	RequiresApproval                  *bool   `json:"requiresApproval,omitempty"`
	Token                             *string `json:"token,omitempty"`
	Tokenize                          *bool   `json:"tokenize,omitempty"`
}

// NewAbstractRedirectPaymentMethodSpecificInput constructs a new AbstractRedirectPaymentMethodSpecificInput instance.
func NewAbstractRedirectPaymentMethodSpecificInput() *AbstractRedirectPaymentMethodSpecificInput {
	return &AbstractRedirectPaymentMethodSpecificInput{}
}
