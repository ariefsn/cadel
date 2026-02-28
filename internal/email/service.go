package email

import (
	"context"
	"fmt"
	"strings"

	"github.com/ariefsn/cadel/clients"
	"github.com/ariefsn/cadel/pkg/env"
	"github.com/ariefsn/cadel/pkg/models"
	"github.com/ariefsn/cadel/pkg/templates"
	"openapi/surat"
)

type emailService struct {
	api  *clients.Api
	tmpl *templates.Manager
	env  *env.Env
}

func NewEmailService(api *clients.Api, tmpl *templates.Manager, e *env.Env) models.EmailService {
	return &emailService{api: api, tmpl: tmpl, env: e}
}

func (s *emailService) Send(ctx context.Context, input models.SendEmailInput) error {
	t, err := s.tmpl.Get(input.Type)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	subject := renderTemplate(t.Subject, input.Values)
	body := renderTemplate(t.Content, input.Values)

	from := surat.NewEmailAccount(s.env.Terkirim.EmailSender)
	if s.env.Terkirim.EmailAlias != "" {
		from.SetName(s.env.Terkirim.EmailAlias)
	}

	toAccount := surat.NewEmailAccount(input.To)
	if input.ToName != "" {
		toAccount.SetName(input.ToName)
	}
	to := []surat.EmailAccount{*toAccount}

	payload := surat.NewEmailPayload(*from, to, subject, body)

	_, _, err = s.api.Surat.EmailAPI.EmailSend(ctx).EmailPayload(*payload).Execute()
	return err
}

// renderTemplate replaces {{ key }} placeholders with the corresponding values.
func renderTemplate(content string, values map[string]string) string {
	pairs := make([]string, 0, len(values)*2)
	for k, v := range values {
		pairs = append(pairs, "{{ "+k+" }}", v)
	}
	return strings.NewReplacer(pairs...).Replace(content)
}
