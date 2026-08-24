# 多阶段构建（M2 使用；MVP 用 go run 即可）
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server
RUN CGO_ENABLED=0 go build -o /out/agent ./cmd/agent

FROM alpine:3.20 AS server
COPY --from=builder /out/server /usr/local/bin/pcdn-server
EXPOSE 8888
ENTRYPOINT ["pcdn-server"]

FROM alpine:3.20 AS agent
COPY --from=builder /out/agent /usr/local/bin/pcdn-agent
ENTRYPOINT ["pcdn-agent"]
