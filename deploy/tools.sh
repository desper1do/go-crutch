#!/bin/bash
set -euo pipefail

mkdir -p .tools/bin
export GOBIN="$PWD/.tools/bin"

case "$1" in
  buf)
    if [[ $("$GOBIN/buf" --version 2>/dev/null || true) != 1.76.0 ]]; then
      go install github.com/bufbuild/buf/cmd/buf@v1.76.0
    fi
    ;;
  plugins)
    if [[ $("$GOBIN/protoc-gen-go" --version 2>/dev/null || true) != "protoc-gen-go v1.36.12" ]]; then
      go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
    fi
    if [[ $("$GOBIN/protoc-gen-go-grpc" --version 2>/dev/null || true) != "protoc-gen-go-grpc 1.6.2" ]]; then
      go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
    fi
    ;;
  lint)
    if [[ $("$GOBIN/golangci-lint" version 2>/dev/null || true) == *"version 2.16.0 "* ]]; then
      exit 0
    fi
    arch=$(go env GOARCH)
    case "$arch" in
      amd64) sha=9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758 ;;
      arm64) sha=528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066 ;;
      *) exit 1 ;;
    esac
    release="golangci-lint-2.16.0-linux-$arch"
    curl -fsSL --retry 3 "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/$release.tar.gz" -o ".tools/$release.tar.gz"
    printf '%s  %s\n' "$sha" ".tools/$release.tar.gz" | sha256sum -c -
    tar -xzf ".tools/$release.tar.gz" -C "$GOBIN" --strip-components=1 "$release/golangci-lint"
    ;;
  *) exit 1 ;;
esac
