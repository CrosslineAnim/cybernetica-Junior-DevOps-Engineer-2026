# ---------- BUILD STAGE ----------
FROM golang:1.22 AS builder

WORKDIR /app

# Copy ALL project files (main.go + anything else)
COPY . .

# Build a small, static binary (no CGO, optimized for size)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o app .

# ---------- RUNTIME STAGE ----------
FROM alpine:latest

WORKDIR /app

# Create non-root user + group (secure, matches task requirements)
RUN addgroup -S appgroup && \
    adduser -S -G appgroup appuser

# Copy the compiled binary from the builder
COPY --from=builder /app/app .

# Fix permissions so the non-root user can run it
RUN chown appuser:appgroup /app/app && \
    chmod 755 /app/app

# Run as non-root user (important security best practice)
USER appuser

EXPOSE 8000

CMD ["./app"]