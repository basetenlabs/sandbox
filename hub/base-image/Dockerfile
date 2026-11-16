ARG SANDBOX_VERSION=latest
FROM docker.io/baseten/sandbox:${SANDBOX_VERSION} AS sandbox-api

FROM node:24-alpine3.23

RUN apk update && apk add --no-cache \
  bash \
  coreutils \
  git \
  python3 \
  py3-pip \
  && rm -rf /var/cache/apk/*

WORKDIR /workspace

COPY --from=sandbox-api /sandbox-api /usr/local/bin/sandbox-api

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/sandbox-api"]