package scheduler

import (
	"context"
	"log"
	"time"

	"example/internal/tasks"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Scheduler struct {
	rdb       *redis.Client
	scheduler *asynq.Scheduler
	lockKey   string
	lockTTL   time.Duration
}

func NewScheduler(redisAddr string) *Scheduler {
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	scheduler := asynq.NewScheduler(asynq.RedisClientOpt{Addr: redisAddr}, &asynq.SchedulerOpts{})

	// Register tasks
	_, err := scheduler.Register("@every 2s", tasks.NewHelloWorldTask())
	if err != nil {
		log.Fatalf("could not register cron job: %v", err)
	}

	return &Scheduler{
		rdb:       rdb,
		scheduler: scheduler,
		lockKey:   "scheduler:lock",
		lockTTL:   5 * time.Second,
	}
}

func (s *Scheduler) Start() {
	go func() {
		for {
			ok, err := s.rdb.SetNX(ctx, s.lockKey, "active", s.lockTTL).Result()
			if err != nil {
				log.Printf("lock error: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			if ok {
				log.Println("Became leader, starting scheduler...")
				s.runAsLeader()
				log.Println("Lost leadership, waiting...")
			} else {
				time.Sleep(2 * time.Second)
			}
		}
	}()
}

func (s *Scheduler) runAsLeader() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start scheduler
	go func() {
		if err := s.scheduler.Run(); err != nil {
			log.Printf("scheduler stopped with error: %v", err)
		}
	}()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ok, err := s.rdb.Expire(ctx, s.lockKey, s.lockTTL).Result()
			if err != nil || !ok {
				log.Println("Lost leadership, shutting down scheduler...")
				s.scheduler.Shutdown()
				return
			}
		}
	}
}
