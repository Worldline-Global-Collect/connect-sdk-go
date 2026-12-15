// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// RiskAssessmentBankAccount represents class RiskAssessmentBankAccount.
type RiskAssessmentBankAccount struct {
	RiskAssessment
	BankAccountBban *BankAccountBban `json:"bankAccountBban,omitempty"`
	BankAccountIban *BankAccountIban `json:"bankAccountIban,omitempty"`
}

// NewRiskAssessmentBankAccount constructs a new RiskAssessmentBankAccount instance.
func NewRiskAssessmentBankAccount() *RiskAssessmentBankAccount {
	return &RiskAssessmentBankAccount{}
}
