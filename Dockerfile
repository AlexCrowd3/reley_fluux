# Используем официальный образ Go
FROM golang:1.21-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем описание зависимостей
COPY go.mod ./
RUN go mod download

# Копируем код и собираем
COPY main.go ./
RUN go build -o relay main.go

# Финальный легкий образ
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/relay .

# Открываем порт
EXPOSE 8080

# Запускаем
CMD ["./relay"]