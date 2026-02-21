FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o logger cmd/main.go


FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root

COPY --from=builder /app/logger ./logger
COPY config/ config/

RUN mkdir -p reports && chmod +x ./logger

CMD ["./logger", "-config", "config/default_rules.yaml"]
