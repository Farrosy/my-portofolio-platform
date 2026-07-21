FROM golang:1.26-alpine AS builder

WORKDIR /workspace

COPY go.work go.work.sum ./
COPY shared/ ./shared/
COPY api/ ./api/
COPY notification-worker/ ./notification-worker/

WORKDIR /workspace/api

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api-server ./cmd/api

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/api-server .

EXPOSE 8080

CMD ["./api-server"]