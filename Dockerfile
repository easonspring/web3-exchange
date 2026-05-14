# Build stage
FROM golang:1.24-alpine AS builder
RUN apk add --no-cache git ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/exchange ./cmd/exchange

# Runtime stage
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
RUN adduser -D -u 1000 app
COPY --from=builder /app/exchange /usr/local/bin/exchange
COPY --from=builder /app/config /etc/exchange/config
USER app
EXPOSE 8080
ENTRYPOINT ["exchange"]
CMD ["--config", "/etc/exchange/config/config.yaml"]
