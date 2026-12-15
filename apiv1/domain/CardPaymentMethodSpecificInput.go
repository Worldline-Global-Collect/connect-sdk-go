// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CardPaymentMethodSpecificInput represents class CardPaymentMethodSpecificInput.
type CardPaymentMethodSpecificInput struct {
	AbstractCardPaymentMethodSpecificInput
	Card                                 *Card                                 `json:"card,omitempty"`
	ClickToPay                           *ClickToPayInput                      `json:"clickToPay,omitempty"`
	// Deprecated: Use threeDSecure.externalCardholderAuthenticationData instead
	ExternalCardholderAuthenticationData *ExternalCardholderAuthenticationData `json:"externalCardholderAuthenticationData,omitempty"`
	IsRecurring                          *bool                                 `json:"isRecurring,omitempty"`
	MerchantInitiatedReasonIndicator     *string                               `json:"merchantInitiatedReasonIndicator,omitempty"`
	NetworkTokenData                     *SchemeTokenData                      `json:"networkTokenData,omitempty"`
	// Deprecated: Use threeDSecure.redirectionData.returnUrl instead
	ReturnURL                            *string                               `json:"returnUrl,omitempty"`
	ThreeDSecure                         *ThreeDSecure                         `json:"threeDSecure,omitempty"`
}

// NewCardPaymentMethodSpecificInput constructs a new CardPaymentMethodSpecificInput instance.
func NewCardPaymentMethodSpecificInput() *CardPaymentMethodSpecificInput {
	return &CardPaymentMethodSpecificInput{}
}
