# Multi-stage build for the verifier gRPC service.
# Stage 1: compile a fully static binary (no libc borrowing).
# Stage 2: FROM scratch — the binary IS the image.

FROM golang:1.27 AS build
WORKDIR /src

# Cache-friendly ordering: dependency layer first, source last.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Payload stage: no shell, no libc, no package manager, no anything.
FROM scratch
COPY --from=build /out/server /server
EXPOSE 50051
ENTRYPOINT ["/server"]
