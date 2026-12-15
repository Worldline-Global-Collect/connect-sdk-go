// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// MandateSepaDirectDebit represents class MandateSepaDirectDebit.
type MandateSepaDirectDebit struct {
	MandateSepaDirectDebitWithMandateID
	Creditor *Creditor `json:"creditor,omitempty"`
}

// NewMandateSepaDirectDebit constructs a new MandateSepaDirectDebit instance.
func NewMandateSepaDirectDebit() *MandateSepaDirectDebit {
	return &MandateSepaDirectDebit{}
}
