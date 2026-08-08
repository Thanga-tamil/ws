FROM golang:latest

WORKDIR /app

COPY . .

RUN apt update

RUN go build -o main cmd/main.go

CMD ["./main"]
