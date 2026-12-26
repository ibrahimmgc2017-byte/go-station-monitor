FROM golang:1.23-alpine
WORKDIR /app
COPY main.go .
RUN go build -o station-monitor main.go
CMD ["./station-monitor"]
