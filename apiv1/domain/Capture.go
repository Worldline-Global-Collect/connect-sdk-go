// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// Capture represents class Capture.
type Capture struct {
	AbstractOrderStatus
	CaptureOutput *CaptureOutput       `json:"captureOutput,omitempty"`
	Status        *string              `json:"status,omitempty"`
	StatusOutput  *CaptureStatusOutput `json:"statusOutput,omitempty"`
}

// NewCapture constructs a new Capture instance.
func NewCapture() *Capture {
	return &Capture{}
}
