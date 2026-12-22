#!/usr/bin/env bash
# Confere nunca.txt: o que nunca pode acontecer neste projeto e a conferência automática que garante cada regra.
#   regra => prova[, outra prova]      Ex.: duas reservas na mesma sala e hora => TestReservaSobreposta, reservas_sem_sobreposicao
# A prova é "roteiro:<nome>", "desempenho:<nome>" ou um texto que exista no código: o nome do teste, da restrição do banco.
# Uso: scripts/promessas.sh           mostra o que falta: no meio da versão, é normal faltar
#      scripts/promessas.sh tudo      falha se faltar: na entrega, regra sem conferência não vale
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
[ -s nunca.txt ] || { echo "Não há nunca.txt: nenhuma regra a conferir."; exit 0; }

tem() { # tem <prova>
  case $1 in
    roteiro:*) [ -f "roteiros/${1#roteiro:}.sh" ] ;;
    desempenho:*) jq -e --arg n "${1#desempenho:}" 'any(.[]; .nome == $n)' desempenho.json > /dev/null 2>&1 ;;
    ?????*) git grep -qF -e "$1" -- . ':!nunca.txt' ':!*.md' ':!papeis' ':!scripts' ':!docs' ':!memoria' ;;
    *) return 1 ;;
  esac
}
faltam=0 regras=0
while IFS= read -r linha; do
  [[ $linha =~ [^[:space:]] && $linha != \#* ]] || continue
  regras=$((regras + 1))
  regra=$(sed -E 's/ *=>.*//' <<< "$linha")
  if [[ $linha != *"=>"* ]]; then echo "FALTA  $regra: sem \"=> prova\""; faltam=$((faltam + 1)); continue; fi
  while IFS= read -r prova; do
    prova=$(sed -E 's/^ +| +$//g' <<< "$prova")
    tem "$prova" || { echo "FALTA  $regra: não achei \"$prova\""; faltam=$((faltam + 1)); }
  done < <(tr ',' '\n' <<< "${linha#*=>}")
done < nunca.txt
echo "$regras regras em nunca.txt, $faltam provas faltando."
[ "${1:-}" != tudo ] || [ $faltam -eq 0 ]
