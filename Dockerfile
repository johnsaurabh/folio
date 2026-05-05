FROM golang:1.22-alpine AS builder

WORKDIR /build

COPY go.mod ./
COPY . .

RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o folio ./cmd/server

# ── Runtime image ─────────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/folio .
COPY migrations/ ./migrations/

EXPOSE 8080

CMD ["./folio"]
