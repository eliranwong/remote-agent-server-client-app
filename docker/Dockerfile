# Stage 1: Build Vue Web/PWA Client
FROM node:22-alpine AS web-builder
WORKDIR /src/client
COPY client/package*.json ./
RUN npm ci
COPY client/ ./
RUN npm run build

# Stage 2: Build Go Remote Agent Server with Embedded Web UI
FROM golang:1.24-alpine AS go-builder
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=web-builder /src/client/dist ./internal/webui/dist
RUN CGO_ENABLED=0 go build -tags embed_webui -o /out/agent-server ./cmd/agent-server

# Stage 3: Minimal Runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata git bash
WORKDIR /app
COPY --from=go-builder /out/agent-server /usr/local/bin/agent-server
EXPOSE 9420
ENV AGENT_SERVER_LISTEN="0.0.0.0:9420"
ENTRYPOINT ["/usr/local/bin/agent-server"]
CMD ["--config", "/etc/agent-server/server.yaml"]
