FROM golang:latest

WORKDIR /app

RUN apt-get update && apt-get install -y gcc

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go mod tidy
RUN go build -o server .

EXPOSE 8080

CMD ["./server", "server"]