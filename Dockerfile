# Dockerfile
FROM golang:1.24.2-alpine AS builder

# Установка необходимых пакетов
RUN apk add --no-cache git gcc musl-dev

# Установка рабочей директории
WORKDIR /app

# Копирование go.mod и go.sum
COPY go.mod go.sum ./

# Загрузка зависимостей
RUN go mod download

# Копирование исходного кода
COPY . .

# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o /app/bin/api ./cmd/api

# Финальный этап
FROM alpine:latest

# Добавление CA сертификатов и timezone
RUN apk --no-cache add ca-certificates tzdata

# Создание непривилегированного пользователя
RUN adduser -D -h /app appuser

# Установка рабочей директории
WORKDIR /app

# Копирование бинарного файла из builder
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/config/config.yaml /app/config/config.yaml

# Копирование миграций
COPY --from=builder /app/migrations /app/migrations

# Копирование файла .env
COPY .env /app/.env

# Установка владельца
RUN chown -R appuser:appuser /app

# Переключение на непривилегированного пользователя
USER appuser

# Экспорт порта
EXPOSE 8080

# Запуск приложения
CMD ["/app/api", "--config", "/app/config/config.yaml"]