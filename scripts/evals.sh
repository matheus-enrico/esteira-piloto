#!/usr/bin/env bash
# Mede um agente de IA: roda os evals de cada parte, com o projeto já no ar, e junta os resultados em .evals/resultado.json.
# Quem chama é "esteira evals", no Mac, onde fica a chave do modelo. Pela entrada padrão chega só uma senha: na saída da
# microVM o sbx a troca pela chave, e ela deixa de valer quando o comando termina. Não roda no porteiro: custa dinheiro.
# Uso: EVALS_MODELO=... EVALS_RODADAS=3 scripts/evals.sh <<< "$senha"     Veja memoria/evals.md.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
DESLOCA=${DESLOCA:-0}
: "${EVALS_MODELO:?}" "${EVALS_RODADAS:?}"
IFS= read -r ANTHROPIC_API_KEY
while IFS=$'\t' read -r pasta _ porta; do export "$(variavel "$pasta")=http://localhost:$((porta + DESLOCA))"; done < <(partes)
export ANTHROPIC_API_KEY EVALS_MODELO EVALS_RODADAS EVALS_SAIDA no_proxy=localhost NO_PROXY=localhost REINO=app$DESLOCA

rm -rf .evals && mkdir .evals
mediu=
while IFS=$'\t' read -r pasta linguagem _ <&3; do
  git ls-files -- "$pasta" | grep -E "$(na_parte . "$linguagem" valor EVALS)" > /dev/null || continue
  mediu=sim EVALS_SAIDA=$PWD/.evals/$pasta.json
  passo "$pasta: evals" com_bancos "app$DESLOCA" "$pasta" na_parte "$pasta" "$linguagem" evals < /dev/null || exit 1
  jq -e 'type == "array" and length > 0 and all(.[]; (.caso | type == "string") and (.rodadas | type == "number" and . > 0)
    and (.acertos | type == "number" and . >= 0) and .acertos <= .rodadas)' "$EVALS_SAIDA" > /dev/null 2>&1 ||
    { echo "FALHOU: $pasta: os evals não escreveram o resultado no formato combinado. Veja memoria/evals.md."; exit 1; }
done 3< <(partes)
[ -n "$mediu" ] || { echo "O projeto ainda não tem evals."; exit 1; }
for arquivo in .evals/*.json; do
  jq --arg parte "$(basename "$arquivo" .json)" 'map({parte: $parte, caso: (.caso | gsub("[[:cntrl:]]"; " ") | .[:90]), rodadas, acertos,
    minimo: (.minimo // 0), tokens_entrada: (.tokens_entrada // 0), tokens_saida: (.tokens_saida // 0)})' "$arquivo"
done | jq -s add > .evals/resultado.json
