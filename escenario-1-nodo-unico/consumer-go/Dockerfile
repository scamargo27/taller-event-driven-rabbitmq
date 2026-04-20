FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go mod tidy && go build -o consumer .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/consumer .
CMD ["./consumer"]
