// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// MandateSepaDirectDebitWithMandateID represents class MandateSepaDirectDebitWithMandateId.
type MandateSepaDirectDebitWithMandateID struct {
	MandateSepaDirectDebitWithoutCreditor
	MandateID *string `json:"mandateId,omitempty"`
}

// NewMandateSepaDirectDebitWithMandateID constructs a new MandateSepaDirectDebitWithMandateID instance.
func NewMandateSepaDirectDebitWithMandateID() *MandateSepaDirectDebitWithMandateID {
	return &MandateSepaDirectDebitWithMandateID{}
}
