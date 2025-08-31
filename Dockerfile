FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o RSSHub .

FROM alpine:3.20

RUN adduser -D appuser
USER appuser

COPY --from=builder /app/RSSHub /usr/local/bin/rsshub

EXPOSE 8400

ENTRYPOINT ["/usr/local/bin/rsshub"]
CMD ["fetch"]
