FROM golang:1.21-alpine AS builder
WORKDIR /app
# Копируем всё сразу
COPY . .
# Принудительно чиним зависимости и создаем go.sum
RUN go mod tidy
# Собираем
RUN go build -o relay main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/relay .
EXPOSE 8080
CMD ["./relay"]