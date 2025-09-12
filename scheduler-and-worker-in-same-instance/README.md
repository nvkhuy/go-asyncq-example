# Asynq Cron Example

This repository demonstrates how to use [**hibiken/asynq**](https://github.com/hibiken/asynq) with Redis to build a **distributed cron job system** in Go.

* **Scheduler**: enqueues tasks at fixed intervals (with leader election so only one scheduler is active).
* **Worker**: consumes tasks concurrently from Redis.
* **Multi-instance safe**: you can run multiple app instances, only one acts as scheduler while all act as workers.

---

## 🚀 Features

* Leader election using Redis (`SETNX + EXPIRE`)
* Automatic failover: if the leader dies, another instance takes over
* Cron job scheduling (`@every 2s` in this example)
* Task distribution across workers with configurable concurrency

---

## 📂 Project Structure

```
.
├── cmd/
│   └── main.go             # entrypoint: runs both scheduler + worker
├── internal/
│   ├── tasks/              # task definitions + handlers
│   ├── scheduler/          # scheduler logic (leader election + cron)
│   └── worker/             # worker logic (task processing)
```

---

## 🛠️ Quickstart

### 1. Run Redis

Using Docker:

```bash
docker run -d --name redis -p 6379:6379 redis:7.2
```

### 2. Clone and run

```bash
git clone https://github.com/yourname/asynq-cron-example.git
cd asynq-cron-example
go run ./cmd
```

You should see:

```
Became leader, starting scheduler...
Worker server started...
Hello World! Task executed at 2025-09-12T22:00:00Z
```

### 3. Multi-instance

Run multiple copies:

```bash
go run ./cmd &
go run ./cmd &
```

* Only **one instance** logs `Became leader, starting scheduler...`.
* All instances run `Worker server started...` and process tasks concurrently.

---

## 📊 Architecture

[//]: # (```mermaid)

[//]: # (flowchart TD)

[//]: # (    subgraph Redis)

[//]: # (        Q[Task Queue])

[//]: # (        L[Lock Key: scheduler:lock])

[//]: # (    end)

[//]: # ()
[//]: # (    subgraph Instance1)

[//]: # (        S1[Scheduler] -->|SETNX lock| L)

[//]: # (        W1[Worker] -->|Pull task| Q)

[//]: # (    end)

[//]: # ()
[//]: # (    subgraph Instance2)

[//]: # (        S2[Scheduler] -->|Fails to lock| L)

[//]: # (        W2[Worker] -->|Pull task| Q)

[//]: # (    end)

[//]: # ()
[//]: # (    subgraph Instance3)

[//]: # (        S3[Scheduler] -->|Fails to lock| L)

[//]: # (        W3[Worker] -->|Pull task| Q)

[//]: # (    end)

[//]: # ()
[//]: # (    S1 -->|Enqueue tasks| Q)

[//]: # (    Q --> W1)

[//]: # (    Q --> W2)

[//]: # (    Q --> W3)

[//]: # (```)

![Flow](../static/scheduler-and-worker-in-same-instance-001.png)

* **Lock key** in Redis ensures only one active scheduler at a time.
* Workers from all instances pull tasks concurrently.

---

## 🔧 Config

* Change cron interval in `scheduler.Register("@every 2s", ...)`.
* Increase worker concurrency in `worker.NewWorker(redisAddr)` config.
* Redis address can be configured with `REDIS_ADDR` env variable (extend as needed).

---

## 📜 License

MIT