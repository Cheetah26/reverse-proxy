FROM alpine

WORKDIR /app

COPY ./build .

ENV CONFIG_LOCATION=/app/data/config.json

EXPOSE 8080
EXPOSE 8443

CMD ["./reverse-proxy"]