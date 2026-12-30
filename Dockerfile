# Build with a Go version that supports ServeMux path values (Go 1.22+).
FROM golang:1.23 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/task-tracker .

# OpenShift-compatible runtime: the platform may assign an arbitrary UID.
FROM registry.access.redhat.com/ubi9/ubi-minimal:latest
WORKDIR /opt/app-root/src
COPY --from=build /out/task-tracker /usr/local/bin/task-tracker
RUN mkdir -p /opt/app-root/src && chmod -R g=u /opt/app-root
ENV DEFAULT_PORT=8080
EXPOSE 8080
USER 1001
ENTRYPOINT ["/usr/local/bin/task-tracker"]
