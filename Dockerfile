# syntax=docker/dockerfile:1

# ---------- build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Кэшируем слой зависимостей отдельно от кода
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Сборка статического бинаря.
# CGO_ENABLED=0  -> статическая линковка, нужен минимальный runtime-образ
# -trimpath      -> убрать абсолютные пути из бинаря
# -ldflags "-s -w" -> убрать debug-символы, бинарь меньше
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/vault \
    ./cmd/app

# ---------- runtime stage ----------
FROM alpine:3.20

# ca-certificates — если пойдёшь в HTTPS наружу
# tzdata — если где-то используется time.LoadLocation
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 appuser

USER appuser
WORKDIR /app

# Копируем только бинарь — никаких исходников в runtime-образе
COPY --from=builder /out/vault /app/vault

# Порт, который слушает приложение (см. HTTP_SERVER_PORT)
EXPOSE 8080

ENTRYPOINT ["/app/vault"]