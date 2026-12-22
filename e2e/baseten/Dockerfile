# Image for .github/workflows/sandbox-e2e.yaml. The workflow puts this commit's
# sandbox-api binary and the compiled integration tests next to this file, so
# the tests run inside the sandbox, against the API that serves it.
FROM node:24-slim

# What the integration tests run: npm (from the base image), nc, pkill, git, curl.
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    git \
    netcat-openbsd \
    procps \
    python3 \
    && rm -rf /var/lib/apt/lists/*

COPY sandbox-api /usr/local/bin/sandbox-api
COPY tests /e2e
COPY run.sh /e2e/run.sh

WORKDIR /workspace

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/sandbox-api"]
