FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY gen/ gen/
COPY internal/ internal/
COPY services/catalog/ services/catalog/
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/catalog ./services/catalog/cmd/catalog

FROM alpine:3.22.2
COPY --from=build /out/catalog /catalog
USER 10001:10001
ENTRYPOINT ["/catalog"]
