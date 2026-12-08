FROM alpine:3.25
ENTRYPOINT ["/vignet"]
STOPSIGNAL SIGINT
COPY vignet /vignet
