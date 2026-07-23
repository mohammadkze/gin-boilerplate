package email

import (
	"fmt"
	"net/smtp"
	"strings"
)

type SMTPProvider struct {
	host     string
	port     int
	username string
	password string
	from     string
}

func NewSMTPProvider(host string, port int, username, password, from string) *SMTPProvider {
	return &SMTPProvider{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

func (s *SMTPProvider) Send(to, subject, body string) error {
	return s.sendEmail(to, subject, body, false)
}

func (s *SMTPProvider) SendHTML(to, subject, htmlBody string) error {
	return s.sendEmail(to, subject, htmlBody, true)
}

func (s *SMTPProvider) SendWithTemplate(to, subject string, templateName string, data map[string]interface{}) error {
	body := s.renderTemplate(templateName, data)
	return s.SendHTML(to, subject, body)
}

func (s *SMTPProvider) sendEmail(to, subject, body string, isHTML bool) error {
	auth := smtp.PlainAuth("", s.username, s.password, s.host)

	headers := make(map[string]string)
	headers["From"] = s.from
	headers["To"] = to
	headers["Subject"] = subject
	if isHTML {
		headers["MIME-Version"] = "1.0"
		headers["Content-Type"] = "text/html; charset=UTF-8"
	} else {
		headers["Content-Type"] = "text/plain; charset=UTF-8"
	}

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	return smtp.SendMail(addr, auth, s.from, []string{to}, []byte(message))
}

func (s *SMTPProvider) renderTemplate(templateName string, data map[string]interface{}) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("<h1>%s</h1>", templateName))
	for key, value := range data {
		builder.WriteString(fmt.Sprintf("<p><strong>%s:</strong> %v</p>", key, value))
	}
	return builder.String()
}
