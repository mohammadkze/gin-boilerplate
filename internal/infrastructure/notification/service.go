package notification

import (
	"fmt"
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type InMemoryNotificationService struct {
	notifications map[int64][]*domain.Notification
	emails        domain.EmailProvider
	sms           domain.SMSProvider
	mu            sync.RWMutex
}

func NewInMemoryNotificationService(emails domain.EmailProvider, sms domain.SMSProvider) *InMemoryNotificationService {
	return &InMemoryNotificationService{
		notifications: make(map[int64][]*domain.Notification),
		emails:        emails,
		sms:           sms,
	}
}

func (s *InMemoryNotificationService) Send(userID int64, notification *domain.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	notification.ID = int64(len(s.notifications[userID]) + 1)
	notification.UserID = userID
	notification.CreatedAt = time.Now()
	notification.Read = false

	s.notifications[userID] = append(s.notifications[userID], notification)

	switch notification.Type {
	case domain.NotificationEmail:
		if s.emails != nil {
			return s.emails.Send("", notification.Title, notification.Message)
		}
	case domain.NotificationSMS:
		if s.sms != nil {
			return s.sms.Send("", notification.Message)
		}
	}

	return nil
}

func (s *InMemoryNotificationService) SendEmail(userID int64, subject, body string) error {
	notification := &domain.Notification{
		Type:    domain.NotificationEmail,
		Title:   subject,
		Message: body,
	}
	return s.Send(userID, notification)
}

func (s *InMemoryNotificationService) SendSMS(userID int64, message string) error {
	notification := &domain.Notification{
		Type:    domain.NotificationSMS,
		Title:   "SMS",
		Message: message,
	}
	return s.Send(userID, notification)
}

func (s *InMemoryNotificationService) SendPush(userID int64, title, body string) error {
	notification := &domain.Notification{
		Type:    domain.NotificationPush,
		Title:   title,
		Message: body,
	}
	return s.Send(userID, notification)
}

func (s *InMemoryNotificationService) GetUserNotifications(userID int64, unreadOnly bool) ([]*domain.Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	notifications := s.notifications[userID]
	if !unreadOnly {
		return notifications, nil
	}

	var unread []*domain.Notification
	for _, n := range notifications {
		if !n.Read {
			unread = append(unread, n)
		}
	}

	return unread, nil
}

func (s *InMemoryNotificationService) MarkAsRead(notificationID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, notifications := range s.notifications {
		for _, n := range notifications {
			if n.ID == notificationID {
				n.Read = true
				now := time.Now()
				n.ReadAt = &now
				return nil
			}
		}
	}

	return fmt.Errorf("notification %d not found", notificationID)
}

func (s *InMemoryNotificationService) MarkAllAsRead(userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for _, n := range s.notifications[userID] {
		if !n.Read {
			n.Read = true
			n.ReadAt = &now
		}
	}

	return nil
}

func (s *InMemoryNotificationService) GetUnreadCount(userID int64) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var count int64
	for _, n := range s.notifications[userID] {
		if !n.Read {
			count++
		}
	}

	return count, nil
}
