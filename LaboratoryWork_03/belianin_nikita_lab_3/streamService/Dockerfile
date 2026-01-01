FROM golang:1.23-alpine AS builder

RUN go install github.com/swaggo/swag/cmd/swag@v1.8.1

WORKDIR /app

# 1. Копируем go.mod
COPY go.mod ./

# 2. Копируем ВЕСЬ код (включая cmd/, internal/)
COPY . .

# 4. Теперь go mod tidy видит ВЕСЬ код и создаёт полный go.sum
RUN go mod tidy

# 6. Сборка
RUN CGO_ENABLED=0 GOOS=linux go build -o stream_main ./cmd/stream_main.go


FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/stream_main .
COPY --from=builder /app/docs ./docs

EXPOSE 8000
CMD ["./stream_main"]