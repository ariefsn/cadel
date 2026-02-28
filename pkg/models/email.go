package models

import "context"

// SendEmailInput holds the data needed to send a templated email.
type SendEmailInput struct {
	To     string            // recipient email address
	ToName string            // recipient name (optional)
	Type   string            // template name (e.g., "forgotPassword", "signUpVerification")
	Values map[string]string // variables to substitute in the template
}

type EmailService interface {
	Send(ctx context.Context, input SendEmailInput) error
}
