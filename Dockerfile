FROM golang:1.23-alpine as builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /order-service ./cmd/app

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /order-service /order-service
EXPOSE 8080 50051
ENTRYPOINT ["/order-service"]
