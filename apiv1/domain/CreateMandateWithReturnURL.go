// This class was auto-generated from the API references found at
// https://apireference.connect.worldline-solutions.com/

package domain

// CreateMandateWithReturnURL represents class CreateMandateWithReturnUrl.
type CreateMandateWithReturnURL struct {
	CreateMandateBase
	ReturnURL *string `json:"returnUrl,omitempty"`
}

// NewCreateMandateWithReturnURL constructs a new CreateMandateWithReturnURL instance.
func NewCreateMandateWithReturnURL() *CreateMandateWithReturnURL {
	return &CreateMandateWithReturnURL{}
}
