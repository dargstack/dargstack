# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# ── base: shared Go module cache ────────────────────────────────────────────
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS base
WORKDIR /src
COPY go.mod go.sum ./
# renovate: datasource=repology depName=alpine_3_24/git
ARG GIT_VERSION="2.54.1-r0"
# renovate: datasource=repology depName=alpine_3_24/gcc
ARG GCC_VERSION="15.2.0-r5"
# renovate: datasource=repology depName=alpine_3_24/musl-dev
ARG MUSL_DEV_VERSION="1.2.6-r3"
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/var/cache/apk \
    go mod download \
    && apk update && apk add git="${GIT_VERSION}" gcc="${GCC_VERSION}" musl-dev="${MUSL_DEV_VERSION}"

# ── copy: shared source snapshot ────────────────────────────────────────────
FROM base AS copy
COPY . .

# ── lint ────────────────────────────────────────────────────────────────────
FROM copy AS lint
# hadolint ignore=DL3062
RUN --mount=type=cache,target=/go/pkg/mod \
    go tool golangci-lint run ./...

# ── test ────────────────────────────────────────────────────────────────────
FROM copy AS test
RUN --mount=type=cache,target=/go/pkg/mod \
    go test -race -coverprofile=/tmp/coverage.txt -covermode=atomic ./...

# ── build ───────────────────────────────────────────────────────────────────
FROM copy AS build
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /out/dargstack \
      ./cmd/dargstack \
    && /out/dargstack --version

# ── final: minimal scratch image ────────────────────────────────────────────
FROM scratch AS final
COPY --from=base /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=lint /src/go.mod /.lint-stage.go.mod
COPY --from=test /src/go.mod /.test-stage.go.mod
COPY --from=build /out/dargstack /usr/local/bin/dargstack
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/dargstack"]
LABEL org.opencontainers.image.source="https://github.com/dargstack/dargstack"
LABEL org.opencontainers.image.description="Docker Swarm stack helper CLI"
