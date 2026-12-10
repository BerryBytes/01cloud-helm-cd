# syntax = docker/dockerfile:experimental

FROM --platform=${BUILDPLATFORM} golang:1.27 AS base
WORKDIR /src
ENV CGO_ENABLED=0
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

FROM golang:1.27 AS build
WORKDIR /opt
ARG TARGETOS
ARG TARGETARCH
COPY . .
RUN mkdir /out && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o /out/01cloud-helm-cd cmd/app/main.go

FROM base AS test
RUN --mount=target=. \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    mkdir /out && go test -v -coverprofile=/out/cover.out ./...

FROM golangci/golangci-lint:v2.16.0-alpine AS lint-base

FROM base AS lint
RUN --mount=target=. \
    --mount=from=lint-base,src=/usr/bin/golangci-lint,target=/usr/bin/golangci-lint \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/golangci-lint \
    golangci-lint run --timeout 10m0s ./... || true


FROM scratch AS unit-test-coverage
COPY --from=unit-test /out/cover.out /cover.out

FROM scratch AS bin-unix
COPY --from=build /out/01cloud-helm-cd /

FROM bin-unix AS bin-linux
FROM bin-unix AS bin-darwin

FROM scratch AS bin-windows
COPY --from=build /out/01cloud-helm-cd /01cloud-helm-cd.exe

FROM bin-${TARGETOS} as bin

FROM alpine:latest as final
WORKDIR /app
RUN touch .env
COPY --from=build /out/01cloud-helm-cd .
CMD ["./01cloud-helm-cd"]
