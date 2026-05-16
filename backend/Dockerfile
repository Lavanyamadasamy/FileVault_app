FROM golang:1.24.1

RUN apt-get update && apt-get install -y poppler-utils

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o server ./cmd

EXPOSE 8080
CMD ["./server"]
