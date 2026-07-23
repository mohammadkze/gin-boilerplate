package job

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type Worker struct {
	queue    domain.JobProvider
	handlers map[string]domain.JobHandler
	quit     chan bool
	wg       sync.WaitGroup
}

func NewWorker(queue domain.JobProvider) *Worker {
	return &Worker{
		queue:    queue,
		handlers: make(map[string]domain.JobHandler),
		quit:     make(chan bool),
	}
}

func (w *Worker) RegisterHandler(jobType string, handler domain.JobHandler) {
	w.handlers[jobType] = handler
}

func (w *Worker) Start() error {
	log.Println("Starting job worker...")
	go w.process()
	return nil
}

func (w *Worker) Stop() {
	log.Println("Stopping job worker...")
	close(w.quit)
	w.wg.Wait()
	log.Println("Job worker stopped")
}

func (w *Worker) process() {
	for {
		select {
		case <-w.quit:
			return
		default:
			job, err := w.queue.Dequeue()
			if err != nil {
				time.Sleep(1 * time.Second)
				continue
			}

			w.wg.Add(1)
			go w.processJob(job)
		}
	}
}

func (w *Worker) processJob(job *domain.Job) {
	defer w.wg.Done()

	handler, ok := w.handlers[job.Type]
	if !ok {
		log.Printf("No handler for job type: %s", job.Type)
		w.queue.Failed(job.ID, fmt.Errorf("no handler for job type: %s", job.Type))
		return
	}

	if err := handler(job); err != nil {
		log.Printf("Job %s failed: %v", job.ID, err)
		if job.Retry < job.MaxRetry {
			w.queue.Retry(job.ID)
		} else {
			w.queue.Failed(job.ID, err)
		}
		return
	}

	if err := w.queue.Complete(job.ID); err != nil {
		log.Printf("Failed to mark job %s as complete: %v", job.ID, err)
	}
}
