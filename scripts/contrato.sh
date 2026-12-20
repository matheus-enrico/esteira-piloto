#!/usr/bin/env bash
# O aplicativo é testado com um servidor de mentira. Aqui ele fala com o de verdade, para um não mudar sem o outro.
# Chamado por scripts/verificar.sh. Sobe as outras partes e roda os testes ContratoTests do aplicativo.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
export DESLOCA=2000 # longe das portas do CLIENTE e do dono

app=$(jq -r '[.[] | select(.linguagem == "apple") | .pasta][0] // empty' partes.json)
[ -n "$app" ] || exit 0
fala=()
while IFS=$'\t' read -r pasta _ porta; do
  [ -n "$porta" ] || continue
  nome=URL_$(tr '[:lower:]-' '[:upper:]_' <<< "$pasta")
  if grep -rqF --include='*.swift' "$nome" "$app/App" "$app/Nucleo/Sources"; then fala+=("$nome=http://localhost:$((porta + DESLOCA))"); fi
done < <(partes)
[ ${#fala[@]} -gt 0 ] || exit 0

trap '"$ESTEIRA_SCRIPTS/aplicacao.sh" parar' EXIT
passo "contrato: subir o servidor" "$ESTEIRA_SCRIPTS/aplicacao.sh" subir < /dev/null || exit 1
export "${fala[@]}" no_proxy=localhost NO_PROXY=localhost
passo "contrato: $app com o servidor de verdade" na_parte "$app" apple contrato < /dev/null || exit 1
echo "contrato: $app e servidor se entendem"
