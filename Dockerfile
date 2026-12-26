# Stage 1: build the Go binary
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Stage 2: minimal runtime image
FROM alpine:3.19
RUN apk add --no-cache curl netcat-openbsd
WORKDIR /app

COPY --from=builder /app/server ./server
COPY cmd/server/config/ ./cmd/server/config/
COPY e2e/testdata/ ./e2e/testdata/

# Run without root. The "app" user owns the emails folder, and a new volume
# mounted there takes the same owner. It also owns the working directory, where
# a configuration can put a SQLite database.
RUN addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app \
  && mkdir -p new-data && chown app:app . new-data
USER app

EXPOSE 8025 1025

HEALTHCHECK --interval=2s --timeout=5s --retries=20 \
  CMD (curl -sf http://localhost:8025/ > /dev/null && nc -z localhost 1025) || exit 1

CMD ["./server", "--init-with-test-data", "e2e/testdata/emails"]
