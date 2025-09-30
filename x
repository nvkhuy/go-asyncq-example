sudo lsof -iTCP -sTCP:ESTABLISHED

curl -X POST http://localhost:8080/enqueue
