FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY internal/platform/migrate internal/platform/migrate
COPY cmd/migrate cmd/migrate
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /migrate ./cmd/migrate

FROM scratch
COPY --from=build /migrate /migrate
USER 10001:10001
ENTRYPOINT ["/migrate"]
