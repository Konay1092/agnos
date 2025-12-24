
FROM golang:1.23-alpine
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go test ./...
RUN go build -o main
CMD ["./main"]
