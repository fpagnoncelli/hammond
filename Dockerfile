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

# The built UI is the same on every platform, so build it once on the native one
# (Node 24 images also no longer exist for arm/v7).
FROM --platform=$BUILDPLATFORM node:24-alpine AS build-stage
WORKDIR /app
COPY ./ui/package*.json ./
RUN npm ci --no-audit --no-fund
COPY ./ui .
# Shown in Settings; the release workflow passes the release version.
ARG VERSION=dev
ENV VITE_APP_VERSION=$VERSION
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
