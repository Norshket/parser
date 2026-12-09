# --- Build stage ---
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Кэшируем зависимости отдельно от исходников
COPY go/go.mod go/go.sum* ./
RUN go mod download

# Копируем исходный код
COPY go/ .

# Сборка статического бинарника
# -s -w уменьшают размер (убирают debug-символы)
# CGO_ENABLED=0 нужен для запуска в alpine/scratch
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /app/server .

# --- Runtime stage ---
FROM alpine:3.20

RUN adduser -D -u 1000 appuser

WORKDIR /app
COPY --from=builder /app/server .

USER appuser

EXPOSE 8080
CMD ["./server"]