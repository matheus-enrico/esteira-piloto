#!/usr/bin/env bash
# Uma cópia descartável do commit atual, para REVIEW e SEC rodarem o que quiserem sem tocar no projeto.
# Uso: scripts/copia.sh <nome>      mostra a pasta. Sem "origin": nada do que se faz lá chega ao projeto ou ao GitHub.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
[[ ${1:-} =~ ^[A-Z]+$ ]] || { echo "Uso: scripts/copia.sh <NOME>" >&2; exit 1; }
cd "$(git rev-parse --show-toplevel)"
[ -z "$(git status --porcelain)" ] || { echo "Há mudança sem commit: a cópia só leva o que está no commit." >&2; exit 1; }
pasta=$HOME/revisao/$1 base=$(git rev-parse "$(base_da_mudanca)") commit=$(git rev-parse HEAD)
rm -rf "$pasta"
mkdir -p "$HOME/revisao"
git clone -q --shared --no-checkout . "$pasta"
git -C "$pasta" remote remove origin
git -C "$pasta" update-ref refs/esteira/base "$base"
git -C "$pasta" -c advice.detachedHead=false checkout -q --detach "$commit"
echo "$pasta"
