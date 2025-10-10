FROM golang:1.25.1-alpine3.21

RUN apk --no-cache add curl

WORKDIR /go/arc/web

COPY . .

RUN go mod download

ENV GO111MODULE=on

RUN go build main.go

CMD ["./main"]