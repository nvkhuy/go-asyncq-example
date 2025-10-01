package scheduler

import (
	"context"
	"log"
	"time"

	"example/internal/tasks"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

type Scheduler struct {
	rdb       *redis.Client
	scheduler *asynq.Scheduler
	lockKey   string
	lockTTL   time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

func NewScheduler(redisAddr string) *Scheduler {
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	scheduler := asynq.NewScheduler(asynq.RedisClientOpt{Addr: redisAddr}, &asynq.SchedulerOpts{})

	// Register tasks
	// Every hour at the top of the hour:
	//_, err := scheduler.Register("0 * * * *", tasks.NewHelloWorldTask(), asynq.Queue("v1"))
	_, err := scheduler.Register("@every 2s", tasks.NewHelloWorldTask())
	if err != nil {
		log.Fatalf("could not register cron job: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Scheduler{
		rdb:       rdb,
		scheduler: scheduler,
		lockKey:   "scheduler:v1:lock",
		lockTTL:   5 * time.Second,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (s *Scheduler) Start() {
	go func() {
		for {
			select {
			case <-s.ctx.Done():
				return
			default:
			}

			ok, err := s.rdb.SetNX(s.ctx, s.lockKey, "active", s.lockTTL).Result()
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
	// start the scheduler
	go func() {
		if err := s.scheduler.Run(); err != nil {
			log.Printf("scheduler stopped with error: %v", err)
		}
	}()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			log.Println("Stopping scheduler…")
			s.scheduler.Shutdown()
			return
		case <-ticker.C:
			ok, err := s.rdb.Expire(s.ctx, s.lockKey, s.lockTTL).Result()
			if err != nil || !ok {
				log.Println("Lost leadership, shutting down scheduler...")
				s.scheduler.Shutdown()
				return
			}
		}
	}
}

func (s *Scheduler) Stop() {
	log.Println("Stopping scheduler...")
	s.cancel()
	s.scheduler.Shutdown()
	log.Println("Scheduler shutdown complete.")
}
