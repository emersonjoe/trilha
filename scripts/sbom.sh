#!/usr/bin/env bash
# Verifica os módulos e escreve um SBOM CycloneDX por módulo.
# Uso: scripts/sbom.sh vX.Y.Z DIRETORIO
# `go mod verify` confere o cache de módulos contra o go.sum; o SBOM sai de
# `go list -m -json all` por scripts/sbom (só biblioteca padrão).
set -euo pipefail

TAG=${1:-}
OUT=${2:-}
[ -n "$TAG" ] && [ -n "$OUT" ] || { echo "uso: scripts/sbom.sh vX.Y.Z DIRETORIO" >&2; exit 2; }

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"
mkdir -p "$OUT"
GEN=$(mktemp -d)/sbom
go build -o "$GEN" ./scripts/sbom

# diretório:nome do arquivo. O raiz é o módulo que a tag nomeia.
for entry in ".:trilha" "otel:trilha-otel" "sqltest:trilha-sqltest" "uitest:trilha-uitest" "bench:trilha-bench"; do
	dir=${entry%%:*}
	name=${entry##*:}
	[ -f "$dir/go.mod" ] || continue
	echo "==> $dir: go mod verify"
	(cd "$dir" && go mod verify)
	(cd "$dir" && go list -m -json all | "$GEN" -version "$TAG") >"$OUT/$name-$TAG.cdx.json"
	echo "    $OUT/$name-$TAG.cdx.json"
done
