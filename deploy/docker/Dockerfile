FROM ubuntu:22.04

WORKDIR /app

COPY ntpfix_v1 /app/ntpfix_v1
COPY config.yaml /app/config.yaml

RUN chmod +x /app/ntpfix_v1

EXPOSE 123/udp

CMD ["/app/ntpfix_v1", "/app/config.yaml"]