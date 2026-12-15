// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// ClickToPaySchemeConfigurationBase represents class ClickToPaySchemeConfigurationBase.
type ClickToPaySchemeConfigurationBase struct {
	SrcInitiatorID *string `json:"srcInitiatorId,omitempty"`
	SrciDpaID      *string `json:"srciDpaId,omitempty"`
}

// NewClickToPaySchemeConfigurationBase constructs a new ClickToPaySchemeConfigurationBase instance.
func NewClickToPaySchemeConfigurationBase() *ClickToPaySchemeConfigurationBase {
	return &ClickToPaySchemeConfigurationBase{}
}
