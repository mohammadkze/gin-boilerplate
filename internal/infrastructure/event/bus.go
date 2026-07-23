package event

import (
	"log"
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/google/uuid"
)

type InMemoryEventBus struct {
	handlers  map[string][]domain.EventHandler
	events    chan *domain.Event
	quit      chan bool
	mu        sync.RWMutex
}

func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]domain.EventHandler),
		events:   make(chan *domain.Event, 100),
		quit:     make(chan bool),
	}
}

func (b *InMemoryEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventType] = append(b.handlers[eventType], handler)
	log.Printf("Subscribed to event: %s", eventType)
	return nil
}

func (b *InMemoryEventBus) Unsubscribe(eventType string, handler domain.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers := b.handlers[eventType]
	for i, h := range handlers {
		if &h == &handler {
			b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}

	return nil
}

func (b *InMemoryEventBus) Publish(event *domain.Event) error {
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	event.CreatedAt = time.Now()

	select {
	case b.events <- event:
		log.Printf("Published event: %s", event.Type)
		return nil
	default:
		log.Printf("Event channel full, dropping event: %s", event.Type)
		return nil
	}
}

func (b *InMemoryEventBus) Start() error {
	log.Println("Starting event bus...")
	go b.processEvents()
	return nil
}

func (b *InMemoryEventBus) Stop() {
	log.Println("Stopping event bus...")
	close(b.quit)
	log.Println("Event bus stopped")
}

func (b *InMemoryEventBus) processEvents() {
	for {
		select {
		case <-b.quit:
			return
		case event := <-b.events:
			b.dispatchEvent(event)
		}
	}
}

func (b *InMemoryEventBus) dispatchEvent(event *domain.Event) {
	b.mu.RLock()
	handlers := b.handlers[event.Type]
	allHandlers := b.handlers["*"]
	b.mu.RUnlock()

	for _, handler := range handlers {
		go func(h domain.EventHandler) {
			if err := h(event); err != nil {
				log.Printf("Event handler error for %s: %v", event.Type, err)
			}
		}(handler)
	}

	for _, handler := range allHandlers {
		go func(h domain.EventHandler) {
			if err := h(event); err != nil {
				log.Printf("Global event handler error for %s: %v", event.Type, err)
			}
		}(handler)
	}
}

func (b *InMemoryEventBus) GetSubscriberCount(eventType string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.handlers[eventType])
}
