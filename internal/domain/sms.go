package domain

type SMSProvider interface {
	Send(to, message string) error
}
