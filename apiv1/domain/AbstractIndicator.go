// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// AbstractIndicator represents class AbstractIndicator.
type AbstractIndicator struct {
	Name  *string `json:"name,omitempty"`
	Value *string `json:"value,omitempty"`
}

// NewAbstractIndicator constructs a new AbstractIndicator instance.
func NewAbstractIndicator() *AbstractIndicator {
	return &AbstractIndicator{}
}
