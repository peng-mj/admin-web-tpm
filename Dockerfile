# Stage 1: Build web
FROM node:20-alpine AS web-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build Go binary
FROM golang:1.22-alpine AS backend-builder
WORKDIR /app/internal
COPY internal/go.mod internal/go.sum ./
RUN go mod download
COPY internal/ ./
COPY --from=web-builder /app/web/dist ./internal/embed/dist/
RUN go build -o /app/server ./cmd/server

# Stage 3: Final runtime image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=backend-builder /app/server .
EXPOSE 8080
CMD ["./server"]
