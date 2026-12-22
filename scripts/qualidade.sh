#!/usr/bin/env bash
# Catraca de qualidade: a mudança pode melhorar o projeto ou deixar igual, nunca piorar.
# Compara com a base da mudança (a versão em preparação ou a ensaio-rigor), medida na hora. Não existe arquivo de referência que alguém possa editar.
# O porteiro usa a cópia deste script que está na ensaio-rigor, e não a do PR.
#
# Rode depois de scripts/verificar.sh, que mede a cobertura, e com tudo no commit.
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1

LINHAS_MAX=400 # por arquivo; quem já passou disso não pode crescer
FOLGA=50       # cobertura: centésimos de ponto que podem cair por arredondamento
BOA=9000       # com 90% ou mais, cair não é piorar: num projeto pequeno, uma linha vale vários pontos

falha() { echo "qualidade: $*" >&2; exit 1; }
[ -z "$(git status --porcelain --untracked-files=no)" ] || falha "há mudança sem commit"
base=$(git merge-base "${BASE_REF:-$(base_da_mudanca)}" HEAD) || falha "não achei a base da mudança"
[ "$(partes | wc -l)" -gt 0 ] || { echo "O projeto ainda não tem código."; exit 0; }

tmp=$(mktemp -d)
trap 'git worktree remove --force "$tmp/ensaio-rigor" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
git worktree add -q --detach "$tmp/ensaio-rigor" "$base" || falha "não consegui abrir a base da mudança"

# mede <raiz> <pasta> <linguagem> <prefixo>: funções complexas e trechos repetidos
mede() {
  : > "$tmp/$4.complexas"; : > "$tmp/$4.repetidos"
  (
    cd "$1" || exit 1
    fontes "$2" "$3" > "$tmp/$4.lista"
    [ -s "$tmp/$4.lista" ] || exit 0
    # Mais de 10 caminhos possíveis, 100 linhas ou 7 parâmetros numa função só.
    lizard -C 10 -L 100 -a 7 -w -f "$tmp/$4.lista" > "$tmp/$4.complexas" 2> "$tmp/log" || [ -s "$tmp/$4.complexas" ] || exit 1
    saida=0
    pmd cpd --language "$(na_parte . "$3" valor CPD)" --minimum-tokens 70 --file-list "$tmp/$4.lista" --format csv \
      > "$tmp/$4.repetidos" 2> "$tmp/log" || saida=$?
    [ $saida -eq 0 ] || [ $saida -eq 4 ]
  ) || { tail -5 "$tmp/log" >&2; falha "não consegui medir $2"; }
}
conta() { grep -c . "$1" || true; }
repetidas() { awk -F, 'NR > 1 { s += $1 * ($3 - 1) } END { print s + 0 }' "$1"; }
pct() { if [ "$1" = nada ]; then echo "não existia"; else printf '%d,%02d%%' $(($1 / 100)) $(($1 % 100)); fi; }
maior() { if [ "$1" -gt "$2" ]; then echo 1; else echo 0; fi; }

# A cobertura da base só muda quando ela muda: guardo o resultado.
cobertura_da_main() { # <pasta> <linguagem>
  local guardado
  guardado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/cobertura-$(git rev-parse "$base")-$1"
  if [ ! -s "$guardado" ]; then
    mkdir -p "$(dirname "$guardado")"
    (cd "$tmp/ensaio-rigor" && na_parte "$1" "$2" preparar && bancos_vazios teste "$1" && com_bancos teste "$1" na_parte "$1" "$2" tudo) > "$tmp/ensaio-rigor.log" 2>&1 < /dev/null ||
      { tail -15 "$tmp/ensaio-rigor.log" >&2; echo "qualidade: a base não passa nos próprios testes" >&2; return 1; }
    (cd "$tmp/ensaio-rigor" && na_parte "$1" "$2" cobertura) > "$guardado"
  fi
  cat "$guardado"
}

erros=0 detalhes=
tabela="| Medida | antes | esta mudança | |
|---|---|---|---|"
linha() { # linha <medida> <antes> <agora> <1 se piorou>
  local marca=ok
  if [ "$4" = 1 ]; then marca="**PIOROU**"; erros=1; fi
  tabela+=$'\n'"| $1 | $2 | $3 | $marca |"
}
limpa() { sed -E 's/^([^:]+):[0-9]+: *warning: */\1: /; s/ at [^ ]+$//' "$1" | sort; }

while IFS=$'\t' read -r pasta linguagem _ <&3; do
  existia=
  if [ -f "$tmp/ensaio-rigor/partes.json" ] && grep -qxF "$pasta"$'\t'"$linguagem" < <(partes "$tmp/ensaio-rigor/partes.json" | cut -f1,2); then existia=sim; fi

  mede "$PWD" "$pasta" "$linguagem" agora
  mede "$tmp/ensaio-rigor" "$pasta" "$linguagem" antes

  a=$(conta "$tmp/antes.complexas") b=$(conta "$tmp/agora.complexas")
  linha "$pasta: funções complexas demais" "$a" "$b" "$(maior "$b" "$a")"
  [ "$b" -le "$a" ] || detalhes+=$'\n'$(comm -13 <(limpa "$tmp/antes.complexas") <(limpa "$tmp/agora.complexas"))

  a=$(repetidas "$tmp/antes.repetidos") b=$(repetidas "$tmp/agora.repetidos")
  linha "$pasta: linhas repetidas" "$a" "$b" "$(maior "$b" "$a")"
  [ "$b" -le "$a" ] || detalhes+=$'\n'"Trechos repetidos (linhas, tokens, vezes, depois linha e arquivo de cada um):"$'\n'$(tail -n +2 "$tmp/agora.repetidos" | sed "s#$PWD/##g")

  b=$(na_parte "$pasta" "$linguagem" cobertura 2>/dev/null)
  [[ $b =~ ^[0-9]+$ ]] || falha "falta a cobertura de $pasta: rode scripts/verificar.sh antes"
  a=nada
  if [ -n "$existia" ]; then a=$(cobertura_da_main "$pasta" "$linguagem") || exit 1; fi
  piorou=0
  if [ "$a" != nada ] && [ "$b" -lt $BOA ] && [ $((b + FOLGA)) -lt "$a" ]; then
    piorou=1; detalhes+=$'\n'"A cobertura de $pasta caiu: teste o que entrou."
  fi
  linha "$pasta: cobertura de linhas" "$(pct "$a")" "$(pct "$b")" $piorou

  grandes=0
  while IFS= read -r arquivo; do
    agora=$(awk 'END { print NR }' "$arquivo")
    [ "$agora" -gt $LINHAS_MAX ] || continue
    antes=$(git show "$base:$arquivo" 2>/dev/null | awk 'END { print NR }')
    [ "$agora" -gt "$antes" ] || continue
    grandes=$((grandes + 1)); detalhes+=$'\n'"$arquivo: tinha $antes linhas, agora $agora (limite $LINHAS_MAX)"
  done < "$tmp/agora.lista"
  linha "$pasta: arquivos grandes que cresceram" 0 $grandes "$(maior $grandes 0)"
done 3< <(partes)

# "Por enquanto" num comentário é problema adiado. Se a causa é de fora do projeto, o link para ela explica e libera.
COMENTARIO='(//|#|/\*|\*|--|<!--).*\b'
adiados=$(while IFS=$'\t' read -r pasta linguagem _; do fontes "$pasta" "$linguagem"; done < <(partes) | tr '\n' '\0' |
  xargs -0 -r git diff -U0 --no-color "$base" HEAD -- 2>/dev/null | grep -E '^\+[^+]' | grep -E -e "$COMENTARIO(TODO|FIXME|HACK|XXX)\b" -e "$COMENTARIO([Gg]ambiarra|[Ww]orkaround|[Pp]or enquanto|[Pp]ara contornar|[Dd]epois (eu )?(arrum|consert|corrig)|([Dd]o not|[Dd]on.t) remove|[Nn]ão remov)" | grep -vE 'https?://' || true)
n=$(grep -c . <<< "$adiados" || true)
linha "comentários que adiam o conserto" - "$n" "$(maior "$n" 0)"
[ "$n" -eq 0 ] || detalhes+=$'\n'"Conserte a causa em vez de explicar por que ficou assim:"$'\n'"$adiados"

echo "$tabela"
[ -z "$detalhes" ] || printf '\nO que resolver (corrija a causa; não esconda o problema nem mude as regras):%s\n' "$detalhes"
[ -z "${GITHUB_STEP_SUMMARY:-}" ] || { echo "## Qualidade"; echo; echo "$tabela"; } >> "$GITHUB_STEP_SUMMARY"
echo
[ $erros -eq 0 ] && echo "Qualidade ok." || echo "Qualidade piorou: devolva ao DEV."
exit $erros
