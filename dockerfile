FROM alpine

COPY ./build /app

CMD ["/app/reverse-proxy", "/app/config.json"]