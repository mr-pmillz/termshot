FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/ cmd/
COPY internal/ internal/
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/termshot ./cmd/termshot

# Keep /bin/sh and BusyBox available for command capture.
FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc AS runtime
COPY LICENSE /usr/share/licenses/termshot/LICENSE
COPY internal/img/fonts/NotoEmoji/OFL.txt /usr/share/licenses/termshot/NotoEmoji.txt
COPY internal/img/fonts/ZedMono/LICENSE.md /usr/share/licenses/termshot/ZedMono.md
COPY internal/img/twemoji/LICENSE /usr/share/licenses/termshot/Twemoji.txt
ENV HOME=/work
USER 10001:10001
WORKDIR /work
ENTRYPOINT ["/usr/local/bin/termshot"]
CMD ["--help"]

# GoReleaser supplies the same binaries that ship in the Linux archives.
FROM runtime AS release
ARG TARGETPLATFORM
COPY --chmod=0755 ${TARGETPLATFORM}/termshot /usr/local/bin/termshot

# A plain docker build compiles from the checkout.
FROM runtime AS local
COPY --from=build /out/termshot /usr/local/bin/termshot
