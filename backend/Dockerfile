# ---------- Build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь проект
COPY . .

# Отключаем CGO → бинарник будет статическим и маленьким
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/api

# ---------- Run stage ----------
FROM alpine:latest

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /app/app .

# Копируем конфиги (из build-стейджа)
COPY --from=builder /app/config ./config

# Переменные окружения
ENV CONFIG_PATH="/app/config"

CMD ["./app"]