FROM golang:1.26-alpine AS builder

WORKDIR /workspace

COPY go.work go.work.sum ./
COPY shared/ ./shared/
COPY api/ ./api/
COPY notification-worker/ ./notification-worker/

WORKDIR /workspace/notification-worker

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/worker ./cmd/worker

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/worker .

CMD ["./worker"]