FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.27.3 AS build

ARG TARGETPLATFORM
ARG BUILDPLATFORM
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG Version

# Build from vendor/ only: no module proxy, no toolchain download, no
# telemetry.
ENV GOFLAGS=-mod=vendor GOPROXY=off GOTOOLCHAIN=local
RUN go telemetry off

WORKDIR /go/src/github.com/AthennaMind/tmux-exporter
COPY . .

RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} GOARM=${TARGETVARIANT#v} CGO_ENABLED=0 \
  go build \
  -tags osusergo,netgo \
  -ldflags "-s -w -X main.version=${Version}" \
  -o /usr/bin/tmux-exporter .

# The exporter runs the tmux binary, so the runtime image needs tmux for
# the target platform. No --platform here on purpose.
FROM alpine:3.24

ARG Version

RUN apk add --no-cache tmux

LABEL org.opencontainers.image.source=https://github.com/AthennaMind/tmux-exporter
LABEL org.opencontainers.image.version=${Version}
LABEL org.opencontainers.image.authors="The AthennaMind Authors admins@athennamind.com"
LABEL org.opencontainers.image.title="tmux Prometheus Exporter"
LABEL org.opencontainers.image.description="Prometheus exporter for tmux sessions, windows and panes"

COPY --from=build /usr/bin/tmux-exporter /usr/bin/tmux-exporter
EXPOSE 10064
ENTRYPOINT ["/usr/bin/tmux-exporter"]
