package domain

import "time"

type NotificationType string

const (
	NotificationEmail    NotificationType = "email"
	NotificationSMS      NotificationType = "sms"
	NotificationPush     NotificationType = "push"
	NotificationInApp    NotificationType = "in_app"
)

type Notification struct {
	ID        int64            `json:"id"`
	UserID    int64            `json:"user_id"`
	Type      NotificationType `json:"type"`
	Title     string           `json:"title"`
	Message   string           `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Read      bool             `json:"read"`
	ReadAt    *time.Time       `json:"read_at,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

type NotificationProvider interface {
	Send(userID int64, notification *Notification) error
	SendEmail(userID int64, subject, body string) error
	SendSMS(userID int64, message string) error
	SendPush(userID int64, title, body string) error
	GetUserNotifications(userID int64, unreadOnly bool) ([]*Notification, error)
	MarkAsRead(notificationID int64) error
	MarkAllAsRead(userID int64) error
	GetUnreadCount(userID int64) (int64, error)
}
