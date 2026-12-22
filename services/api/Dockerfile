# Fruit Music API — multi-stage image
# Build from repository root:
#   docker build -f services/api/Dockerfile -t fruit-music-api .

# Go 1.27.5 起包含近期标准库安全修复；
# 后续安全版本发布时请同步更新此标签，避免镜像长期停留在旧工具链。
FROM golang:1.27.5-alpine AS build
WORKDIR /src

RUN apk add --no-cache git ca-certificates && update-ca-certificates

ENV GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0
ENV GOOS=linux

COPY services/api/go.mod services/api/go.sum* ./services/api/
WORKDIR /src/services/api
RUN go mod download || true

COPY services/api/ ./
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Alpine 3.21 支持期至 2026-11-01；3.24 支持至 2028-06-01。
FROM alpine:3.24
RUN apk add --no-cache ca-certificates tzdata \
  && adduser -D -H -u 10001 appuser

WORKDIR /app
COPY --from=build /out/server /app/server
COPY --from=build /src/services/api/data /app/data
COPY --from=build /src/services/api/internal/config/config.json /app/internal/config/config.json

ENV HOST=0.0.0.0 \
    PORT=3080 \
    TZ=Asia/Shanghai

USER appuser
EXPOSE 3080

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3080/health >/dev/null || exit 1

ENTRYPOINT ["/app/server"]
