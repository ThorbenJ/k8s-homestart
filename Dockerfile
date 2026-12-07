# syntax=docker/dockerfile:1
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/k8s-homestart ./cmd/k8s-homestart

FROM debian:bookworm-slim
RUN useradd --system --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin --uid 65532 homestart
COPY --from=build /out/k8s-homestart /usr/local/bin/k8s-homestart
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/k8s-homestart"]
