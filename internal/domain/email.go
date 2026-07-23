package domain

type EmailProvider interface {
	Send(to, subject, body string) error
	SendHTML(to, subject, htmlBody string) error
	SendWithTemplate(to, subject string, templateName string, data map[string]interface{}) error
}

type EmailMessage struct {
	To       []string
	Subject  string
	Body     string
	HTMLBody string
	From     string
	ReplyTo  string
	CC       []string
	BCC      []string
}
