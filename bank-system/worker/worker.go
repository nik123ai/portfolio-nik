package worker

import (
 "context"
 "sync"

 "bank-system/storage"
)

type Job struct {
 FromID int
 ToID   int
 Amount int64
 Result chan error
}

type Pool struct {
 queue   chan Job
 store   *storage.Storage
 workers int
 wg      sync.WaitGroup
}

func NewPool(store *storage.Storage, workers int) *Pool {
 if workers < 1 {
  workers = 1
 }

 return &Pool{
  queue:   make(chan Job, 100),
  store:   store,
  workers: workers,
 }
}

// Start запускает Worker Goroutines.
func (p *Pool) Start(ctx context.Context) {
 for i := 0; i < p.workers; i++ {
  p.wg.Add(1)

  go func() {
   defer p.wg.Done()

   for {
    select {
    case <-ctx.Done():
     return

    case job := <-p.queue:
     if ctx.Err() != nil {
      return
     }

     err := p.store.Transfer(
      job.FromID,
      job.ToID,
      job.Amount,
     )

     job.Result <- err
    }
   }
  }()
 }
}

// Submit отправляет задачу в очередь.
func (p *Pool) Submit(
 ctx context.Context,
 fromID, toID int,
 amount int64,
) error {
 job := Job{
  FromID: fromID,
  ToID:   toID,
  Amount: amount,
  Result: make(chan error, 1),
 }

 select {
 case p.queue <- job:
 case <-ctx.Done():
  return ctx.Err()
 }

 select {
 case err := <-job.Result:
  return err

 case <-ctx.Done():
  return ctx.Err()
 }
}

// Stop ожидает завершения Worker Goroutines.
func (p *Pool) Stop() {
 p.wg.Wait()
}