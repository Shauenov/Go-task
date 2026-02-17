# Build Stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o app cmd/app/main.go

# Run Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/app .
# Copy migrations if needed, or rely on volume mapping in docker-compose for dev
# For production readiness, migrations should ideally be part of the image or run properly.
# We'll stick to basic setup for now.

EXPOSE 8080
CMD ["./app"]
