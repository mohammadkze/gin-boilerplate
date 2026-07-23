package job

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/google/uuid"
	_redis "github.com/go-redis/redis/v7"
)

const (
	jobQueueKey    = "jobs:pending"
	jobProcessingKey = "jobs:processing"
	jobFailedKey   = "jobs:failed"
	jobKeyPrefix   = "job:"
)

type RedisJobQueue struct {
	client *_redis.Client
}

func NewRedisJobQueue(client *_redis.Client) *RedisJobQueue {
	return &RedisJobQueue{client: client}
}

func (q *RedisJobQueue) Enqueue(job *domain.Job) error {
	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	job.Status = "pending"
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()

	data, err := json.Marshal(job)
	if err != nil {
		return err
	}

	pipe := q.client.Pipeline()
	pipe.Set(jobKeyPrefix+job.ID, data, 0)
	pipe.LPush(jobQueueKey, job.ID)
	_, err = pipe.Exec()
	return err
}

func (q *RedisJobQueue) Dequeue() (*domain.Job, error) {
	result, err := q.client.BRPop(1*time.Second, jobQueueKey).Result()
	if err != nil {
		return nil, err
	}

	jobID := result[1]
	data, err := q.client.Get(jobKeyPrefix + jobID).Bytes()
	if err != nil {
		return nil, err
	}

	var job domain.Job
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, err
	}

	job.Status = "processing"
	job.UpdatedAt = time.Now()

	updatedData, _ := json.Marshal(job)
	pipe := q.client.Pipeline()
	pipe.Set(jobKeyPrefix+job.ID, updatedData, 0)
	pipe.SAdd(jobProcessingKey, job.ID)
	pipe.Exec()

	return &job, nil
}

func (q *RedisJobQueue) Complete(jobID string) error {
	data, err := q.client.Get(jobKeyPrefix + jobID).Bytes()
	if err != nil {
		return err
	}

	var job domain.Job
	if err := json.Unmarshal(data, &job); err != nil {
		return err
	}

	job.Status = "completed"
	job.UpdatedAt = time.Now()

	updatedData, _ := json.Marshal(job)
	pipe := q.client.Pipeline()
	pipe.Set(jobKeyPrefix+job.ID, updatedData, 24*time.Hour)
	pipe.SRem(jobProcessingKey, job.ID)
	_, err = pipe.Exec()
	return err
}

func (q *RedisJobQueue) Failed(jobID string, jobErr error) error {
	data, err := q.client.Get(jobKeyPrefix + jobID).Bytes()
	if err != nil {
		return err
	}

	var job domain.Job
	if err := json.Unmarshal(data, &job); err != nil {
		return err
	}

	job.Status = "failed"
	job.Error = jobErr.Error()
	job.UpdatedAt = time.Now()

	updatedData, _ := json.Marshal(job)
	pipe := q.client.Pipeline()
	pipe.Set(jobKeyPrefix+job.ID, updatedData, 24*time.Hour)
	pipe.SRem(jobProcessingKey, job.ID)
	pipe.SAdd(jobFailedKey, job.ID)
	_, err = pipe.Exec()
	return err
}

func (q *RedisJobQueue) Retry(jobID string) error {
	data, err := q.client.Get(jobKeyPrefix + jobID).Bytes()
	if err != nil {
		return err
	}

	var job domain.Job
	if err := json.Unmarshal(data, &job); err != nil {
		return err
	}

	job.Status = "pending"
	job.Retry++
	job.Error = ""
	job.UpdatedAt = time.Now()

	updatedData, _ := json.Marshal(job)
	pipe := q.client.Pipeline()
	pipe.Set(jobKeyPrefix+job.ID, updatedData, 0)
	pipe.SRem(jobFailedKey, job.ID)
	pipe.LPush(jobQueueKey, job.ID)
	_, err = pipe.Exec()
	return err
}

func (q *RedisJobQueue) GetJob(jobID string) (*domain.Job, error) {
	data, err := q.client.Get(jobKeyPrefix + jobID).Bytes()
	if err != nil {
		return nil, fmt.Errorf("job not found: %w", err)
	}

	var job domain.Job
	if err := json.Unmarshal(data, &job); err != nil {
		return nil, err
	}

	return &job, nil
}
