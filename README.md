# Go Asynq Examples

This repository contains examples of using [**hibiken/asynq**](https://github.com/hibiken/asynq) with Redis in Go.
Asynq is a powerful background job and task queue library that supports delayed jobs, scheduled jobs, and distributed
workers.

---

## 📂 Examples

* **`scheduler-and-worker-in-same-instance`**
  Demonstrates how to run a **scheduler and worker in the same process**.

    * Leader election with Redis ensures **only one scheduler is active** when multiple instances are deployed.
    * All instances run **workers** that pull tasks from Redis concurrently.

---

## 📊 Flow Chart

* **`scheduler-and-worker-in-same-instance`**

![Flow](./static/scheduler-and-worker-in-same-instance-001.png)

---

## 🚀 How it works

* **One leader scheduler** enqueues cron jobs into Redis.
* **All workers** across instances consume jobs concurrently.
* If the leader dies, another instance automatically takes over leadership.

---

## 🛠️ Next Steps

* Explore the code in [`scheduler-and-worker-in-same-instance`](./scheduler-and-worker-in-same-instance).
* Run with Docker Compose to start Redis quickly.
* Extend the examples with custom tasks and more workers.
