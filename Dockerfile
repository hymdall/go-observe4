FROM golang:1.25-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -o go-observe4 ./backend

FROM alpine:latest
RUN apk add --no-cache ca-certificates curl
WORKDIR /root/
COPY --from=builder /app/go-observe4 .
EXPOSE 8080
CMD ["./go-observe4"]
