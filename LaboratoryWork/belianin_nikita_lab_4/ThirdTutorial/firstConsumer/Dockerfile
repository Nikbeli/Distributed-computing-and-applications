FROM golang:1.25

WORKDIR /app

# Копируем модули и загружаем зависимости
COPY go.mod go.sum ./
RUN go mod download


# Копируем исходный код
COPY . .

# Сборка
RUN go build -o firstConsumer .

# Запуск
CMD ["./firstConsumer"]