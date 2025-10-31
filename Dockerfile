FROM golang:1.24 AS builder

WORKDIR /app
COPY . .
RUN go build -o scheduler ./main.go

FROM ubuntu:latest

WORKDIR /app
COPY --from=builder /app/scheduler .
COPY web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db

EXPOSE 7540

CMD ["./scheduler"]
