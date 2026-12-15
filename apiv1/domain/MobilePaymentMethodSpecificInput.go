// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// MobilePaymentMethodSpecificInput represents class MobilePaymentMethodSpecificInput.
type MobilePaymentMethodSpecificInput struct {
	AbstractMobilePaymentMethodSpecificInput
	DecryptedPaymentData             *DecryptedPaymentData                 `json:"decryptedPaymentData,omitempty"`
	EncryptedPaymentData             *string                               `json:"encryptedPaymentData,omitempty"`
	IsRecurring                      *bool                                 `json:"isRecurring,omitempty"`
	MerchantInitiatedReasonIndicator *string                               `json:"merchantInitiatedReasonIndicator,omitempty"`
	PaymentProduct320SpecificInput   *MobilePaymentProduct320SpecificInput `json:"paymentProduct320SpecificInput,omitempty"`
}

// NewMobilePaymentMethodSpecificInput constructs a new MobilePaymentMethodSpecificInput instance.
func NewMobilePaymentMethodSpecificInput() *MobilePaymentMethodSpecificInput {
	return &MobilePaymentMethodSpecificInput{}
}
