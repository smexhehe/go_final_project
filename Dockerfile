FROM golang:1.25.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o todo .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/todo .
COPY --from=builder /app/web ./web

ENV TODO_DBFILE=/data/scheduler.db

CMD ["./todo"]