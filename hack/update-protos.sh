#!/usr/bin/env bash
#
#
# It assumes the installation of i) Google proto buffer compiler at
# https://github.com/google/protobuf (after v2.6.1) and ii) the Go codegen
# plugin at https://github.com/golang/protobuf (after 2015-02-20). If you have
# not, please install them first.


set -o errexit
set -o nounset
set -o pipefail

cd "$(git rev-parse --show-toplevel)"

echo "Cleaning up generated proto files"
OLD_GENERATED_PROTO_FILES=$(find proto -type f | awk '/pb(\.gw)?\.go/{ print $1 }' | sort)
for file in $OLD_GENERATED_PROTO_FILES; do
    echo "  ${file}"
    rm "${file}"
done

echo "Generating proto files"
PROTO_FILES=$(find proto -type f | sort)
for file in $PROTO_FILES; do
    echo "  ${file}"
    protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       $file
done
