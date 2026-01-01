# Ну чтоо собираем оообраз

# === БИИИЛДИМСЯ! (builder) ===
FROM golang:1.25-alpine AS builder

# Ставим рабочую директорию внутри контейнера
WORKDIR /app

# Скопируем все файлы из текущей директории (и даже main.go в /app)
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o generator main.go

# === Финальный образ ===
FROM alpine:latest

# Сертификаты добавим (на всякий случай)
RUN apk --no-cache add ca-certificates

WORKDIR /root

# Копируем бинарники из builder-стадии
COPY --from=builder /app/generator .

# Заааапускаемся
CMD ["./generator"]