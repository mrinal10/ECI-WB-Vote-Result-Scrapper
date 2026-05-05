# ── Build stage ──
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o vote-scraper .

# ── Runtime stage ──
FROM scratch
WORKDIR /app
COPY --from=builder /app/vote-scraper .
COPY index.html .
# data dir will be mounted as a volume
EXPOSE 8080
ENTRYPOINT ["/app/vote-scraper"]
