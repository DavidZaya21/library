FROM golang
WORKDIR /app
COPY . .
COPY go.mod go.sum
RUN go mod tidy
RUN  ls /app
RUN go build -o main server.go
EXPOSE 8080
CMD ["./main"]