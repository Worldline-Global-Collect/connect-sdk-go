// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AutomaticReloadBillingDetails represents class AutomaticReloadBillingDetails.
type AutomaticReloadBillingDetails struct {
	BaseBillingDetails
	AutomaticReloadPaymentThresholdAmount *int64 `json:"automaticReloadPaymentThresholdAmount,omitempty"`
}

// NewAutomaticReloadBillingDetails constructs a new AutomaticReloadBillingDetails instance.
func NewAutomaticReloadBillingDetails() *AutomaticReloadBillingDetails {
	return &AutomaticReloadBillingDetails{}
}
