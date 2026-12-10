#!/bin/sh
# Checks the module the way CI does: formatting, vet, tests, the two examples, the glyph table
# and the three generators against their pinned upstream release.
#
#   ./check.sh                     # everything but the generators, which need a checkout
#   ./check.sh ../kubai-icons      # with upstream at that path, the generators too
set -eu

cd "$(dirname "$0")"
upstream=${1:-}

echo "gofmt"
test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }

echo "go vet"
go vet ./...

echo "go test"
go test ./...

echo "examples build"
go build -o /dev/null ./examples/gallery
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o /dev/null ./examples/gallery

echo "glyph table"
go run ./gen/glyphs | diff -u gen/glyphs.json -

if [ -n "$upstream" ]; then
	echo "generated icons match upstream"
	node gen/generate.mjs --upstream "$upstream" --check
	node gen/duotone.mjs --upstream "$upstream" --check
	node gen/line.mjs --upstream "$upstream" --check
fi

echo "ok"
