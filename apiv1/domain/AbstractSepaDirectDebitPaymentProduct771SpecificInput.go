// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractSepaDirectDebitPaymentProduct771SpecificInput represents class AbstractSepaDirectDebitPaymentProduct771SpecificInput.
type AbstractSepaDirectDebitPaymentProduct771SpecificInput struct {
	// Deprecated: Use existingUniqueMandateReference or mandate.uniqueMandateReference instead
	MandateReference *string `json:"mandateReference,omitempty"`
}

// NewAbstractSepaDirectDebitPaymentProduct771SpecificInput constructs a new AbstractSepaDirectDebitPaymentProduct771SpecificInput instance.
func NewAbstractSepaDirectDebitPaymentProduct771SpecificInput() *AbstractSepaDirectDebitPaymentProduct771SpecificInput {
	return &AbstractSepaDirectDebitPaymentProduct771SpecificInput{}
}
