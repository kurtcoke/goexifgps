#!/usr/bin/env bash

# Do some test related things that I run
# over and over again after changes


# Show output of each command being run in this script
set -x

go install github.com/kurtcoke/goexifgps/cmd/cmdtool


# Run tests
go test


# Build everything in project
go build ./...


go get ./...


# Fix formatting
go fmt
