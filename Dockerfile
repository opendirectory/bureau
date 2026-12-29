# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/bureau .

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /out/bureau /usr/bin/bureau

ENTRYPOINT ["/usr/bin/bureau"]
