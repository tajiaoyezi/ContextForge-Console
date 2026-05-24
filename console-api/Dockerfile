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
# 预建 /token 占位目录 — runtime stage COPY 进去 + named volume 挂载时
# Docker 会从镜像继承 owner/perm（distroless 无 shell 不能 mkdir/chown，故必须 builder 准备）
RUN mkdir -p /out/token

# Runtime stage — distroless 减 attack surface
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/console-api /app/console-api
# /token 必须存在且 owned by nonroot — 否则 docker named volume mount 后 root 拥有，
# console-api 用 nonroot 跑 EnsureToken 写 /token/console-token 报 permission denied
COPY --from=builder --chown=nonroot:nonroot /out/token /token
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/console-api"]
