// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CardFraudResults represents class CardFraudResults.
type CardFraudResults struct {
	FraudResults
	AvsResult       *string                      `json:"avsResult,omitempty"`
	CvvResult       *string                      `json:"cvvResult,omitempty"`
	Fraugster       *FraugsterResults            `json:"fraugster,omitempty"`
	RetailDecisions *FraudResultsRetailDecisions `json:"retailDecisions,omitempty"`
}

// NewCardFraudResults constructs a new CardFraudResults instance.
func NewCardFraudResults() *CardFraudResults {
	return &CardFraudResults{}
}
