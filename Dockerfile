#frontend build

FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

#backend build

FROM golang:1.27-alpine AS backend-builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

FROM alpine:3.21
WORKDIR /app

#app build

COPY --from=backend-builder /app/server ./server
COPY --from=frontend-builder /app/frontend/dist ./dist

EXPOSE 8080
CMD ["./server"]