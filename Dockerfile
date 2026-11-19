# syntax=docker/dockerfile:1
#
# Three stages: build the frontend with Node, build the Go binary with the
# frontend embedded, then copy that single static binary into a distroless
# image with no shell and no package manager, running as a non-root user.
#
# The two build stages run on the build machine's own platform
# (--platform=$BUILDPLATFORM) and Go cross-compiles for the target, so a
# multi-arch image builds fast without emulation.

FROM --platform=$BUILDPLATFORM node:24.12-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS go
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
# Dependencies first: this layer stays cached until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/
COPY --from=web /src/web/dist/ web/dist/
# CGO_ENABLED=0: a fully static binary, which distroless/static needs.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/teamkube ./cmd/teamkube

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=go /out/teamkube /teamkube
# 65532 is the "nonroot" user of distroless images.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/teamkube"]
