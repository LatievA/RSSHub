FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o RSSHub ./cmd

FROM alpine:3.20

RUN adduser -D appuser
USER appuser

COPY --from=builder /app/RSSHub /RSSHub

EXPOSE 8400

CMD ["./RSSHub"]