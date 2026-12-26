#!/bin/sh
# Monta a versão do navegador em dist/: o wasm, as páginas e os pacotes dos repos.
# uso: scripts/build-web.sh [repo extra...]
set -e

out=dist
rm -rf "$out"
mkdir -p "$out/packs"

echo "compilando o wasm..."
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -trimpath -o "$out/game.wasm" .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
cp web/*.html web/*.css "$out/"

# o próprio jogo sempre entra
go run ./cmd/pack -o "$out/packs/detached-head.pack" -manifest "$out/packs/index.json" .
for repo in "$@"; do
	name=$(basename "$(realpath "$repo")")
	go run ./cmd/pack -o "$out/packs/$name.pack" -manifest "$out/packs/index.json" "$repo"
done

echo "pronto: $out/ ($(du -sh "$out" | cut -f1))"
