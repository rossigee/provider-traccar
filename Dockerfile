# ====================================================================================
# Dockerfile for provider-traccar
#
# This Dockerfile builds the Crossplane provider-traccar runtime image.
# It follows the standard Crossplane provider build patterns.
#
# Usage:
#   docker build -t ghcr.io/rossigee/provider-traccar:latest .
#   docker build --platform linux/amd64 -t ghcr.io/rossigee/provider-traccar:linux-amd64 .
#   docker build --platform linux/arm64 -t ghcr.io/rossigee/provider-traccar:linux-arm64 .
#

# ====================================================================================
# Build Stage
FROM golang:1.27.5 AS builder

# Set environment variables
ENV GOOS=linux
ENV GOARCH=amd64
ENV CGO_ENABLED=0

# Set the Go project path
ARG GO_PROJECT=github.com/rossigee/provider-traccar
ARG VERSION=0.0.0

# Set the output directory
ARG GO_OUT_DIR=/go/bin

# Create the output directory
RUN mkdir -p ${GO_OUT_DIR}

# Build the provider
RUN go build -ldflags "-X ${GO_PROJECT}/internal/version.Version=${VERSION}" \
    -o ${GO_OUT_DIR}/provider ./cmd/provider

# ====================================================================================
# Runtime Stage
FROM gcr.io/distroless/static-debian11:nonroot

# Copy the provider binary from the builder stage
COPY --from=builder ${GO_OUT_DIR}/provider /provider

# Set the entrypoint
ENTRYPOINT ["/provider"]
