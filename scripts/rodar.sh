#!/usr/bin/env bash
# Roda um comando dentro de uma parte, com os bancos dela no ar, vazios e com as migrações aplicadas.
# Uso: scripts/rodar.sh <pasta> <comando...>     Ex.: scripts/rodar.sh api go test ./internal/rotas
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
pasta=${1:-}
linguagem=$(jq -r --arg p "$pasta" '.[] | select(.pasta == $p) | .linguagem' partes.json)
[ -n "$linguagem" ] && [ $# -gt 1 ] || { echo "Uso: scripts/rodar.sh <pasta> <comando...>. Pastas: $(partes | cut -f1 | paste -sd' ' -)"; exit 1; }
shift
passo "$pasta: banco de dados" bancos_vazios teste "$pasta" || exit 1
passo "$pasta: migrações" com_bancos teste "$pasta" na_parte "$pasta" "$linguagem" migrar || exit 1
registra rodar "$pasta" "$@"
com_bancos teste "$pasta" na_parte "$pasta" "$linguagem" "$@"
