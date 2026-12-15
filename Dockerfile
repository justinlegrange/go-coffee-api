FROM golang:1.27

WORKDIR /usr/src/app
COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/coffee-api-server ./...

CMD ["coffee-api-server"]
