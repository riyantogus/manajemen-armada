# Stage 1: build
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api

# Stage 2: runtime
FROM alpine:3.20

RUN apk add --no-cache tzdata
ENV TZ=Asia/Jakarta

WORKDIR /app
COPY --from=builder /app/api .

EXPOSE 8080

CMD ["./api"]