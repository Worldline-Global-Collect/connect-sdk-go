// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RiskAssessmentCard represents class RiskAssessmentCard.
type RiskAssessmentCard struct {
	RiskAssessment
	Card *Card `json:"card,omitempty"`
}

// NewRiskAssessmentCard constructs a new RiskAssessmentCard instance.
func NewRiskAssessmentCard() *RiskAssessmentCard {
	return &RiskAssessmentCard{}
}
