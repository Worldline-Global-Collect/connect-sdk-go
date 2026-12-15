// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractMobilePaymentMethodSpecificInput represents class AbstractMobilePaymentMethodSpecificInput.
type AbstractMobilePaymentMethodSpecificInput struct {
	AbstractPaymentMethodSpecificInput
	AuthorizationMode                      *string                `json:"authorizationMode,omitempty"`
	CustomerReference                      *string                `json:"customerReference,omitempty"`
	InitialSchemeTransactionID             *string                `json:"initialSchemeTransactionId,omitempty"`
	OriginalTransactionLinkID              *string                `json:"originalTransactionLinkId,omitempty"`
	Recurring                              *CardRecurrenceDetails `json:"recurring,omitempty"`
	RequiresApproval                       *bool                  `json:"requiresApproval,omitempty"`
	SkipFraudService                       *bool                  `json:"skipFraudService,omitempty"`
	Token                                  *string                `json:"token,omitempty"`
	Tokenize                               *bool                  `json:"tokenize,omitempty"`
	UnscheduledCardOnFileRequestor         *string                `json:"unscheduledCardOnFileRequestor,omitempty"`
	UnscheduledCardOnFileSequenceIndicator *string                `json:"unscheduledCardOnFileSequenceIndicator,omitempty"`
}

// NewAbstractMobilePaymentMethodSpecificInput constructs a new AbstractMobilePaymentMethodSpecificInput instance.
func NewAbstractMobilePaymentMethodSpecificInput() *AbstractMobilePaymentMethodSpecificInput {
	return &AbstractMobilePaymentMethodSpecificInput{}
}
