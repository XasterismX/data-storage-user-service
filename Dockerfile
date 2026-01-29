FROM golang:1.25 AS builder
WORKDIR app

COPY . .
RUN go mod tidy && go build -o app app/data-storage-user-service

CMD ["app"]

