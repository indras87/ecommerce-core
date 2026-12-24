# REGISTRY bisa diganti mirror bila Docker Hub tidak terjangkau, mis. mirror.gcr.io/library
ARG REGISTRY=docker.io/library
FROM ${REGISTRY}/golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM ${REGISTRY}/alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H app
COPY --from=build /api /usr/local/bin/api
USER app
EXPOSE 8080
CMD ["api"]
