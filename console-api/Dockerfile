# task-7.3 §5.3 console-api Dockerfile — 多 stage: golang build → distroless runtime
# D7 ADR-007 docker compose 部署形态 + D5 secure-by-default。

# Build stage
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# 静态 build（distroless 无 libc）
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags='-s -w' -o /out/console-api ./cmd/console-api

# Runtime stage — distroless 减 attack surface
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/console-api /app/console-api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/console-api"]
