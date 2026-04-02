FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

WORKDIR /app/services/ingest

RUN go build -o main ./cmd

CMD ["./main"]