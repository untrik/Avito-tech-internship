FROM golang:1.25.3-alpine3.22 AS builder



WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o avito ./cmd/reviewer-service



FROM alpine:3.20

WORKDIR /app

RUN adduser -D appuser
USER appuser

COPY --from=builder /app/avito .
COPY config ./config

ENV CONFIG_PATH=/app/config/local.yaml

EXPOSE 8080

CMD ["./avito"]
