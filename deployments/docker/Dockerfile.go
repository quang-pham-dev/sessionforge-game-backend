# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY . .
ARG SERVICE=go-gateway
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/app ./cmd/${SERVICE}

FROM alpine:3.22 AS runtime
RUN apk add --no-cache busybox-extras && \
    addgroup -S sessionforge && adduser -S -G sessionforge sessionforge
COPY --from=build /out/app /usr/local/bin/app
USER sessionforge
ENTRYPOINT ["/usr/local/bin/app"]
