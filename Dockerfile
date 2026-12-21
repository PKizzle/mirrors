# Build the manager binary
FROM --platform=${BUILDPLATFORM} golang:1.24.3 AS builder

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT

ARG GOOS=$TARGETOS
ARG GOARCH=$TARGETARCH

WORKDIR /go/src/github.com/ktsstudio/mirrors

RUN --mount=type=bind,target=/go/src/github.com/ktsstudio/mirrors/go.mod,src=./go.mod \
    --mount=type=bind,target=/go/src/github.com/ktsstudio/mirrors/go.sum,src=./go.sum \
    --mount=type=cache,target=/go/pkg/mod \
    go mod download

ENV CGO_ENABLED=0

# Copy the go source
COPY . .

# Build
RUN --mount=type=cache,sharing=locked,target=/go/pkg/mod \
    --mount=type=cache,id=go-build-$TARGETARCH$TARGETVARIANT,sharing=locked,target=/root/.cache/go-build \
    GOARM="${TARGETVARIANT#v}" go build \
        -a -o /go/manager main.go

# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /go/manager .
USER 65532:65532

ENTRYPOINT ["/manager"]
