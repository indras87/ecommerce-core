ARG REGISTRY=docker.io/library
FROM ${REGISTRY}/postgres:17-alpine
RUN apk add --no-cache rclone curl tzdata
ENV TZ=Asia/Jakarta
COPY backup.sh restore-check.sh /usr/local/bin/
RUN chmod +x /usr/local/bin/backup.sh /usr/local/bin/restore-check.sh && echo '0 2 * * * /usr/local/bin/backup.sh >> /proc/1/fd/1 2>&1' > /etc/crontabs/root
ENTRYPOINT ["crond", "-f", "-l", "8"]
