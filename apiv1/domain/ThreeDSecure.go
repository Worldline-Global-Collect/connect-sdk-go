// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// ThreeDSecure represents class ThreeDSecure.
type ThreeDSecure struct {
	AbstractThreeDSecure
	ExternalCardholderAuthenticationData *ExternalCardholderAuthenticationData `json:"externalCardholderAuthenticationData,omitempty"`
	RedirectionData                      *RedirectionData                      `json:"redirectionData,omitempty"`
}

// NewThreeDSecure constructs a new ThreeDSecure instance.
func NewThreeDSecure() *ThreeDSecure {
	return &ThreeDSecure{}
}
