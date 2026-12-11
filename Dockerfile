ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}-alpine AS builder
RUN apk update && apk add alpine-sdk git && rm -rf /var/cache/apk/*
RUN mkdir -p /api
WORKDIR /api
COPY ./server/go.mod .
COPY ./server/go.sum .
RUN go mod download
COPY ./server .
RUN go build -o ./app .

FROM node:24-alpine AS build-stage
# Vue CLI 4 / webpack 4 hash with MD4, which needs the legacy OpenSSL provider
ENV NODE_OPTIONS=--openssl-legacy-provider
WORKDIR /app
COPY ./ui/package*.json ./
RUN apk add --no-cache autoconf automake build-base nasm libc6-compat python3 py3-pip py3-setuptools make g++ libpng-dev zlib-dev pngquant

RUN npm install
COPY ./ui .
RUN npm run build


FROM alpine:latest
LABEL org.opencontainers.image.source="https://github.com/fpagnoncelli/hammond"
ENV CONFIG=/config
ENV DATA=/assets
ENV UID=998
ENV PID=100
ENV GIN_MODE=release
RUN apk update && apk add ca-certificates tzdata && rm -rf /var/cache/apk/*
# The image runs as root by default (existing volumes are owned by root), but
# also works under any non-root UID, as Kubernetes runAsUser does: data
# directories belong to group 0 and are group-writable (fsGroup also works).
RUN mkdir -p /config /assets /api && \
    chgrp 0 /config /assets && \
    chmod 0775 /config /assets
VOLUME ["/config", "/assets"]
WORKDIR /api
COPY --from=builder /api/app .
#COPY dist ./dist
COPY --from=build-stage /app/dist ./dist
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s \
    CMD wget -qO- "http://127.0.0.1:${PORT:-3000}/api/health/live" >/dev/null || exit 1
ENTRYPOINT ["./app"]
