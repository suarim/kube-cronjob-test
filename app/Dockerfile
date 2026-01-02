FROM golang:1.24.5-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o app

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/app .

CMD ["./app"]
