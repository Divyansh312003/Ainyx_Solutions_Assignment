FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/user-age-api ./cmd/server

FROM alpine:3.20

RUN adduser -D -H appuser
USER appuser

WORKDIR /app
COPY --from=builder /bin/user-age-api /app/user-age-api

EXPOSE 8080
ENTRYPOINT ["/app/user-age-api"]
