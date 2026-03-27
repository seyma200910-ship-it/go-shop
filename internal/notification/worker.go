package notification

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job struct {
	OrderID int64
	UserID  int64
	Message string
}

type WorkerPool struct {
	jobs chan Job
	wg   sync.WaitGroup
}

func NewWorkerPool(buffer int) *WorkerPool {
	return &WorkerPool{
		jobs: make(chan Job, buffer),
	}
}

func (p *WorkerPool) Start(ctx context.Context, workers int) {
	for i := 1; i <= workers; i++ {
		p.wg.Add(1)

		go func(workerID int) {
			defer p.wg.Done()

			log.Printf("notification worker %d started", workerID)

			for {
				select {
				case <-ctx.Done():
					log.Printf("notification worker %d stopped", workerID)
					return

				case job, ok := <-p.jobs:
					if !ok {
						log.Printf("notification worker %d channel closed", workerID)
						return
					}

					p.process(job, workerID)
				}
			}
		}(i)
	}
}

func (p *WorkerPool) process(job Job, workerID int) {
	log.Printf(
		"worker=%d processing notification: user_id=%d order_id=%d message=%q",
		workerID,
		job.UserID,
		job.OrderID,
		job.Message,
	)

	time.Sleep(500 * time.Millisecond)

	log.Printf(
		"worker=%d notification sent: user_id=%d order_id=%d",
		workerID,
		job.UserID,
		job.OrderID,
	)
}

func (p *WorkerPool) Enqueue(job Job) {
	select {
	case p.jobs <- job:
	default:
		log.Printf(
			"notification queue is full, dropping job: user_id=%d order_id=%d",
			job.UserID,
			job.OrderID,
		)
	}
}

func (p *WorkerPool) Shutdown() {
	close(p.jobs)
	p.wg.Wait()
}
