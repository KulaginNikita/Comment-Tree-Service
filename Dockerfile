FROM golang:1.24-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /build/commenttree ./cmd/commenttree

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /build/commenttree .
COPY --from=builder /build/config/config.yml ./config/config.yml
COPY --from=builder /build/web ./web
COPY --from=builder /build/migrations ./migrations

EXPOSE 8080

CMD ["./commenttree", "--config", "config/config.yml"]

