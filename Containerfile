# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY --exclude=web --exclude=tests . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /serverwar ./cmd/server

# Runtime stage
FROM alpine:3.23

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /serverwar /app/serverwar
COPY --from=builder /app/migrations /app/migrations

RUN adduser -D -g '' appuser
USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/serverwar"]
