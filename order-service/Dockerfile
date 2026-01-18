FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod tidy
COPY . .
RUN go build -o order-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/order-service .
EXPOSE 8080
CMD ["./order-service"]
