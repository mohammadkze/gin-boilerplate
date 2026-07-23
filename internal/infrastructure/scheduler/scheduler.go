package scheduler

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type TaskHandler func(task *domain.ScheduledTask) error

type SimpleScheduler struct {
	tasks    map[string]*domain.ScheduledTask
	handlers map[string]TaskHandler
	quit     chan bool
	mu       sync.RWMutex
}

func NewSimpleScheduler() *SimpleScheduler {
	return &SimpleScheduler{
		tasks:    make(map[string]*domain.ScheduledTask),
		handlers: make(map[string]TaskHandler),
		quit:     make(chan bool),
	}
}

func (s *SimpleScheduler) RegisterHandler(name string, handler TaskHandler) {
	s.handlers[name] = handler
}

func (s *SimpleScheduler) AddTask(task *domain.ScheduledTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; exists {
		return fmt.Errorf("task %s already exists", task.ID)
	}

	task.CreatedAt = time.Now()
	task.Enabled = true
	s.tasks[task.ID] = task

	return nil
}

func (s *SimpleScheduler) RemoveTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[taskID]; !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	delete(s.tasks, taskID)
	return nil
}

func (s *SimpleScheduler) EnableTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Enabled = true
	return nil
}

func (s *SimpleScheduler) DisableTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task %s not found", taskID)
	}

	task.Enabled = false
	return nil
}

func (s *SimpleScheduler) GetTask(taskID string) (*domain.ScheduledTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task %s not found", taskID)
	}

	return task, nil
}

func (s *SimpleScheduler) ListTasks() ([]*domain.ScheduledTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*domain.ScheduledTask
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *SimpleScheduler) Start() error {
	log.Println("Starting scheduler...")
	go s.run()
	return nil
}

func (s *SimpleScheduler) Stop() {
	log.Println("Stopping scheduler...")
	close(s.quit)
	log.Println("Scheduler stopped")
}

func (s *SimpleScheduler) run() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.quit:
			return
		case <-ticker.C:
			s.executePendingTasks()
		}
	}
}

func (s *SimpleScheduler) executePendingTasks() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	for _, task := range s.tasks {
		if !task.Enabled {
			continue
		}

		if task.NextRun.IsZero() || task.NextRun.Before(now) {
			go s.executeTask(task)
			task.LastRun = &now
			task.NextRun = s.calculateNextRun(task.Schedule)
		}
	}
}

func (s *SimpleScheduler) executeTask(task *domain.ScheduledTask) {
	handler, exists := s.handlers[task.Handler]
	if !exists {
		log.Printf("No handler for task: %s", task.Handler)
		return
	}

	log.Printf("Executing task: %s", task.Name)
	if err := handler(task); err != nil {
		log.Printf("Task %s failed: %v", task.Name, err)
	} else {
		log.Printf("Task %s completed", task.Name)
	}
}

func (s *SimpleScheduler) calculateNextRun(schedule string) time.Time {
	now := time.Now()
	switch schedule {
	case "every_minute":
		return now.Add(1 * time.Minute)
	case "every_hour":
		return now.Add(1 * time.Hour)
	case "every_day":
		return now.Add(24 * time.Hour)
	case "every_week":
		return now.Add(7 * 24 * time.Hour)
	case "every_month":
		return now.Add(30 * 24 * time.Hour)
	default:
		return now.Add(1 * time.Hour)
	}
}
