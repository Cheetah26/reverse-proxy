FROM golang:alpine

WORKDIR /usr/local/src/reverse-proxy/

COPY ./ ./

RUN go mod download
RUN go build -o /app/reverse-proxy .

CMD ["/app/reverse-proxy"]