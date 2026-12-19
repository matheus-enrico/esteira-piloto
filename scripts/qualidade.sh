#!/usr/bin/env bash
# Catraca de qualidade: a mudança pode melhorar o projeto ou deixar igual, nunca piorar.
# Compara com a main, medida na hora. Não existe arquivo de referência que alguém possa editar.
# O porteiro usa a cópia deste script que está na main, e não a do PR.
#
# Rode depois de ./mvnw -q verify, que gera a cobertura, e com tudo no commit.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1

REGRAS=${REGRAS:-$PWD/scripts/regras-pmd.xml}
MVN=${MVN:-./mvnw}
LINHAS_MAX=400 # por arquivo; quem já passou disso não pode crescer
FOLGA=50       # cobertura: centésimos de ponto que podem cair por arredondamento
FONTES=src/main/java

falha() { echo "qualidade: $*" >&2; exit 1; }
[ -z "$(git status --porcelain --untracked-files=no)" ] || falha "há mudança sem commit"
base=$(git merge-base "${BASE_REF:-origin/main}" HEAD) || falha "não achei a main"
[ -f target/site/jacoco/jacoco.csv ] || falha "falta a cobertura: rode ./mvnw -q verify antes"

tmp=$(mktemp -d)
trap 'git worktree remove --force "$tmp/main" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
git worktree add -q --detach "$tmp/main" "$base" || falha "não consegui abrir a main"

# mede <pasta> <prefixo>: grava os achados do PMD e os trechos repetidos
mede() {
  : > "$tmp/$2.pmd"; : > "$tmp/$2.cpd"
  [ -d "$1/$FONTES" ] || return 0
  (
    cd "$1" || exit 1
    saida=0
    pmd check --no-progress --no-cache -d "$FONTES" -R "$REGRAS" -f text > "$tmp/$2.pmd" 2> "$tmp/$2.log" || saida=$?
    [ $saida -eq 0 ] || [ $saida -eq 4 ] || exit 1
    saida=0
    pmd cpd --language java --minimum-tokens 70 --dir "$FONTES" --format csv > "$tmp/$2.cpd" 2>> "$tmp/$2.log" || saida=$?
    [ $saida -eq 0 ] || [ $saida -eq 4 ]
  ) || { tail -5 "$tmp/$2.log" >&2; falha "o PMD falhou"; }
}
conta() { grep -c . "$1" || true; }
repetidas() { awk -F, 'NR > 1 { s += $1 * ($3 - 1) } END { print s + 0 }' "$1"; }
cobertura() { awk -F, 'NR > 1 { f += $8; c += $9 } END { if (f + c) printf "%d", c * 10000 / (f + c); else print "nada" }' "$1"; }
pct() { if [ "$1" = nada ]; then echo "sem código"; else printf '%d,%02d%%' $(($1 / 100)) $(($1 % 100)); fi; }

mede "$PWD" agora
mede "$tmp/main" antes

# A cobertura da main só muda quando a main muda: guardo o resultado.
guardado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/cobertura-$(git rev-parse "$base")"
if [ ! -s "$guardado" ]; then
  mkdir -p "$(dirname "$guardado")"
  (cd "$tmp/main" && "$MVN" -B -ntp -q -Djacoco.haltOnFailure=false verify) > "$tmp/mvn.log" 2>&1 ||
    { tail -15 "$tmp/mvn.log" >&2; falha "a main não passa nos próprios testes"; }
  cobertura "$tmp/main/target/site/jacoco/jacoco.csv" > "$guardado"
fi

erros=0
tabela="| Medida | main | esta mudança | |
|---|---|---|---|"
linha() { # linha <medida> <antes> <agora> <1 se piorou>
  local marca=ok
  if [ "$4" = 1 ]; then marca="**PIOROU**"; erros=1; fi
  tabela+=$'\n'"| $1 | $2 | $3 | $marca |"
}
maior() { if [ "$1" -gt "$2" ]; then echo 1; else echo 0; fi; }

a=$(conta "$tmp/antes.pmd"); b=$(conta "$tmp/agora.pmd")
linha "Problemas de código (PMD)" "$a" "$b" "$(maior "$b" "$a")"
a=$(repetidas "$tmp/antes.cpd"); b=$(repetidas "$tmp/agora.cpd")
linha "Linhas repetidas" "$a" "$b" "$(maior "$b" "$a")"

a=$(<"$guardado"); b=$(cobertura target/site/jacoco/jacoco.csv)
piorou=0
if [ "$a" != nada ] && [ "$b" != nada ] && [ $((b + FOLGA)) -lt "$a" ]; then piorou=1; fi
linha "Cobertura de linhas" "$(pct "$a")" "$(pct "$b")" $piorou

grandes=()
while IFS= read -r arquivo; do
  agora=$(awk 'END { print NR }' "$arquivo")
  [ "$agora" -gt $LINHAS_MAX ] || continue
  antes=$(git show "$base:$arquivo" 2>/dev/null | awk 'END { print NR }')
  if [ "$agora" -gt "$antes" ]; then grandes+=("$arquivo: tinha $antes linhas, agora $agora (limite $LINHAS_MAX)"); fi
done < <(git ls-files "$FONTES" | grep '\.java$')
linha "Arquivos grandes que cresceram" 0 "${#grandes[@]}" "$(maior "${#grandes[@]}" 0)"

echo "$tabela"
if [ $erros -ne 0 ]; then
  echo
  echo "O que resolver (corrija a causa; não esconda o problema nem mude as regras):"
  # Só o que é novo, sem contar mudança de linha.
  limpa() { sed -E 's/^([^:]+):[0-9]+:[[:space:]]*/\1: /' "$1" | sort; }
  comm -13 <(limpa "$tmp/antes.pmd") <(limpa "$tmp/agora.pmd")
  if [ "$(repetidas "$tmp/agora.cpd")" -gt "$(repetidas "$tmp/antes.cpd")" ]; then
    echo "Trechos repetidos (linhas, tokens, vezes, depois linha e arquivo de cada um):"
    tail -n +2 "$tmp/agora.cpd" | sed "s#$PWD/##g"
  fi
  [ ${#grandes[@]} -eq 0 ] || printf '%s\n' "${grandes[@]}"
  [ $piorou -eq 0 ] || echo "A cobertura caiu. Veja target/site/jacoco/jacoco.csv e teste o que entrou."
fi
[ -z "${GITHUB_STEP_SUMMARY:-}" ] || { echo "## Qualidade"; echo; echo "$tabela"; } >> "$GITHUB_STEP_SUMMARY"
echo
[ $erros -eq 0 ] && echo "Qualidade ok." || echo "Qualidade piorou: devolva ao DEV."
exit $erros
