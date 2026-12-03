# ── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.26-alpine AS builder

WORKDIR /app

# git is needed for go mod download with VCS stamping
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a statically-linked binary with debug info stripped
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -trimpath -o /app/server ./cmd/server

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────
FROM alpine:3.20

WORKDIR /app

# ca-certificates: HTTPS outbound calls (e.g. Stripe webhooks)
# tzdata: correct time-zone handling in queries / logs
RUN apk --no-cache add ca-certificates tzdata && \
    # Create a dedicated non-root user (least-privilege principle)
    addgroup -S promentor && adduser -S -G promentor promentor

COPY --from=builder /app/server /app/server

# The binary must be owned by the app user
RUN chown promentor:promentor /app/server

USER promentor

EXPOSE 8080

# Use ENTRYPOINT so the binary receives OS signals for graceful shutdown
ENTRYPOINT ["/app/server"]
