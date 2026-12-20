#!/usr/bin/env bash
# Cada parte é testada sozinha, com uma imitação das outras. Aqui ela fala com as de verdade, para uma não mudar sem a outra.
# Chamado por scripts/verificar.sh, e também roda sozinho. A parte que cita URL_<PASTA> chama aquela outra: precisa de testes
# de contrato, que rodam com o projeto inteiro no ar. Depois rodam de novo com a outra desligada. Aí têm de falhar:
# teste vazio, pulado ou que nem chama a outra passaria igual, e não prova nada.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1
export DESLOCA=20000 # longe das portas do CLIENTE e do dono, e das que os navegadores bloqueiam
DESLIGADA=http://localhost:29999

cita() { git grep --untracked -lwF -e "$2" -- "$1" ':!*.md' > /dev/null; } # cita <pasta> <texto>
com_as_outras() { migrar && contrato; }
roda() { bancos_vazios teste "$1" && com_bancos teste "$1" na_parte "$1" "$2" com_as_outras; }

erros=0 conversas=() # pasta, linguagem e as outras que ela chama
while IFS=$'\t' read -r pasta linguagem _; do
  chama=
  while IFS=$'\t' read -r outra _ porta; do
    [ "$outra" != "$pasta" ] || continue
    if cita "$pasta" "$(variavel "$outra")"; then
      chama+=" $outra"
    elif fontes "$pasta" "$linguagem" | tr '\n' '\0' | xargs -0 grep -nE "(localhost|127\.0\.0\.1):$porta([^0-9]|$)" /dev/null; then
      echo "FALHOU: $pasta: a linha acima aponta para a parte $outra com endereço fixo. Use o que vem em $(variavel "$outra")."
      erros=1
    fi
  done < <(partes)
  [ -n "$chama" ] || continue
  if ! git ls-files --cached --others --exclude-standard -- "$pasta" | grep -E "$(na_parte . "$linguagem" valor CONTRATO)" > /dev/null; then
    echo "FALHOU: $pasta chama$chama e não tem teste de contrato. Veja \"Contrato\" em memoria/$linguagem.md."
    erros=1
  fi
  conversas+=("$pasta"$'\t'"$linguagem"$'\t'"$chama")
done < <(partes)
[ $erros -eq 0 ] || exit 1
[ ${#conversas[@]} -gt 0 ] || exit 0

inicio=$SECONDS
trap '"$ESTEIRA_SCRIPTS/aplicacao.sh" parar' EXIT
passo "contrato: subir o projeto inteiro" "$ESTEIRA_SCRIPTS/aplicacao.sh" subir < /dev/null || exit 1
while IFS=$'\t' read -r pasta _ porta; do export "$(variavel "$pasta")=http://localhost:$((porta + DESLOCA))"; done < <(partes)
export no_proxy=localhost NO_PROXY=localhost REINO=app$DESLOCA

for conversa in "${conversas[@]}"; do
  IFS=$'\t' read -r pasta linguagem chama <<< "$conversa"
  passo "contrato: $pasta com$chama de verdade" roda "$pasta" "$linguagem" < /dev/null || { erros=1; continue; }
  for outra in $chama; do
    if (export "$(variavel "$outra")=$DESLIGADA"; roda "$pasta" "$linguagem") > /dev/null 2>&1 < /dev/null; then
      echo "FALHOU: contrato: os testes de $pasta passam até com $outra desligada. Falta um que chame $outra de verdade, sem pular. Veja \"Contrato\" em memoria/$linguagem.md."
      erros=1
    fi
  done
done
[ $erros -ne 0 ] || echo "contrato: $(printf '%s\n' "${conversas[@]}" | awk -F'\t' '{ printf "%s%s com%s", (NR > 1 ? "; " : ""), $1, $3 }') se entendem, $((SECONDS - inicio))s"
exit $erros
