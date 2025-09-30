# Dockerfile
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app cmd/main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=build /app /app/app
EXPOSE 8080
ENTRYPOINT ["/app/app"]