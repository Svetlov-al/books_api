FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
	go build -ldflags="-s -w" -o books-api ./cmd/books

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app/books-api .
COPY --from=builder /app/config ./config

EXPOSE 8082

RUN chmod +x /root/books-api

WORKDIR /root

CMD ["./books-api"]
