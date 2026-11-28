FROM scratch
COPY bot /bot
COPY ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
ARG BOT_ENV
ARG ONEBOT_WS_URL
ARG ONEBOT_TOKEN
ENV BOT_ENV=${BOT_ENV} \
    ONEBOT_WS_URL=${ONEBOT_WS_URL} \
    ONEBOT_TOKEN=${ONEBOT_TOKEN}
USER 65532:65532
ENTRYPOINT ["/bot"]
