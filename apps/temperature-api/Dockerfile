FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go build -o temperature-api .

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/temperature-api ./temperature-api

EXPOSE 8081

CMD ["./temperature-api"]