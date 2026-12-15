// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RiskAssessment represents class RiskAssessment.
type RiskAssessment struct {
	FraudFields      *FraudFields            `json:"fraudFields,omitempty"`
	Merchant         *MerchantRiskAssessment `json:"merchant,omitempty"`
	Order            *OrderRiskAssessment    `json:"order,omitempty"`
	PaymentProductID *int32                  `json:"paymentProductId,omitempty"`
}

// NewRiskAssessment constructs a new RiskAssessment instance.
func NewRiskAssessment() *RiskAssessment {
	return &RiskAssessment{}
}
