# Этап сборки
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Убрали COPY .env ./ — это лишнее и небезопасное действие
RUN CGO_ENABLED=0 GOOS=linux go build -o /main ./cmd/main.go

# Этап запуска
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /main .
EXPOSE 1234
CMD ["./main"]