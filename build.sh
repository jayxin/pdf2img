#!/usr/bin/env bash

set -e

export GO111MODULE="on"
# static build
export CGO_ENABLED=0

DIST_PREFIX="pdf2img"
TARGET_DIR="dist"
PLATFORMS="linux/amd64 linux/arm64 windows/amd64"

MODULE_NAME="pdf2img"
BUILD_VERSION=$(cat version)
COMMIT_ID=$(git rev-parse HEAD)

LDFLAGS="-extldflags=-static -w -s"

rm -rf $TARGET_DIR
mkdir $TARGET_DIR

for p in $PLATFORMS ; do
    export GOOS=$(echo $p | cut -d '/' -f 1)
    export GOARCH=$(echo $p | cut -d '/' -f 2)

    export TARGET=$TARGET_DIR/${DIST_PREFIX}-${BUILD_VERSION}-${GOOS}-${GOARCH}
    if [ "$GOOS" == "windows" ] ; then
        export TARGET=$TARGET_DIR/${DIST_PREFIX}-${BUILD_VERSION}-${GOOS}-${GOARCH}.exe
    fi

    echo "build -> $TARGET"
    go build -mod=vendor -trimpath -o $TARGET \
      -ldflags "$LDFLAGS"
done
