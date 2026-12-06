# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS builder

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux GOMAXPROCS=2 GOMEMLIMIT=512MiB

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -p 2 -ldflags="-s -w" -o /out/audit ./cmd/audit && \
    go build -p 2 -ldflags="-s -w" -o /out/script ./script

FROM alpine:3.21

RUN apk add --no-cache ca-certificates wget
WORKDIR /app

COPY --from=builder /out/audit /app/audit
COPY --from=builder /out/script /app/script
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

EXPOSE 8001

ENTRYPOINT ["/app/docker-entrypoint.sh"]
