package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type SendGridProvider struct {
	apiKey string
	from   string
}

type SendGridMessage struct {
	Personalizations []struct {
		To      []struct {
			Email string `json:"email"`
			Name  string `json:"name,omitempty"`
		} `json:"to"`
		Subject string `json:"subject"`
	} `json:"personalizations"`
	From struct {
		Email string `json:"email"`
		Name  string `json:"name,omitempty"`
	} `json:"from"`
	Subject string      `json:"subject"`
	Content []struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"content"`
}

func NewSendGridProvider(apiKey, from string) *SendGridProvider {
	return &SendGridProvider{
		apiKey: apiKey,
		from:   from,
	}
}

func (s *SendGridProvider) Send(to, subject, body string) error {
	return s.sendEmail(to, subject, body, "text/plain")
}

func (s *SendGridProvider) SendHTML(to, subject, htmlBody string) error {
	return s.sendEmail(to, subject, htmlBody, "text/html")
}

func (s *SendGridProvider) SendWithTemplate(to, subject string, templateName string, data map[string]interface{}) error {
	body := s.renderTemplate(templateName, data)
	return s.SendHTML(to, subject, body)
}

func (s *SendGridProvider) sendEmail(to, subject, body, contentType string) error {
	msg := SendGridMessage{
		Personalizations: []struct {
			To      []struct {
				Email string `json:"email"`
				Name  string `json:"name,omitempty"`
			} `json:"to"`
			Subject string `json:"subject"`
		}{
			{
				To: []struct {
					Email string `json:"email"`
					Name  string `json:"name,omitempty"`
				}{
					{Email: to},
				},
				Subject: subject,
			},
		},
		Subject: subject,
		Content: []struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}{
			{Type: contentType, Value: body},
		},
	}
	msg.From.Email = s.from

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.sendgrid.com/v3/mail/send", bytes.NewReader(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("SendGrid error: %s", string(body))
	}

	return nil
}

func (s *SendGridProvider) renderTemplate(templateName string, data map[string]interface{}) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("<h1>%s</h1>", templateName))
	for key, value := range data {
		builder.WriteString(fmt.Sprintf("<p><strong>%s:</strong> %v</p>", key, value))
	}
	return builder.String()
}
