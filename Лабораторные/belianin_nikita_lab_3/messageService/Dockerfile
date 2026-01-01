# Dockerfile для message-service
FROM golang:1.23-alpine AS builder

# Установка swag той же версии
RUN go install github.com/swaggo/swag/cmd/swag@v1.8.1

WORKDIR /app

# Копируем go.mod
COPY go.mod ./

# Сначала копируем ВЕСЬ код, иначе go mod tidy не увидит импорты
COPY . .

# Теперь go mod tidy видит ВЕСЬ код и создаёт полный go.sum
RUN go mod tidy

# Сборка
RUN CGO_ENABLED=0 GOOS=linux go build -o message_main ./cmd/message_main.go


# Финальный образ
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/message_main .
COPY --from=builder /app/docs ./docs

EXPOSE 8083
CMD ["./message_main"]