# syntax=docker/dockerfile:1
FROM golang:1.24.3 as builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 go build -ldflags="-s -w -extldflags '-static'" -o /notifier ./cmd/notifier/main.go

FROM debian:bullseye-slim
WORKDIR /app
COPY --from=builder /notifier /notifier
CMD ["/notifier"] 