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
    go build -p 2 -ldflags="-s -w" -o /out/api ./cmd/api && \
    go build -p 2 -ldflags="-s -w" -o /out/scripts ./scripts

FROM alpine:3.21

RUN apk add --no-cache ca-certificates wget
WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder /out/scripts /app/scripts
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

EXPOSE 8000

ENTRYPOINT ["/app/docker-entrypoint.sh"]
