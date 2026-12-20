#!/usr/bin/env bash
# Confere as regras da memória: índice e notas curtos, toda nota no índice, nenhum link quebrado.
set -u
cd "$(git rev-parse --show-toplevel)/memoria" || exit 1

MAX=40
erros=0
erro() { echo "ERRO memoria/$1"; erros=1; }
linhas() { awk 'END { print NR }' "$1"; }

[ "$(linhas INDEX.md)" -le $MAX ] || erro "INDEX.md: $(linhas INDEX.md) linhas, o limite é $MAX. Junte linhas parecidas."

while IFS= read -r nota; do
  [ "$(linhas "$nota")" -le $MAX ] || erro "$nota: $(linhas "$nota") linhas, o limite é $MAX. Divida em duas notas."
  case $nota in
    tarefas/*) ;;  # o histórico tem uma linha só no índice, para a pasta toda
    *) grep -qF -- "- $nota " INDEX.md || erro "$nota: falta a linha no INDEX.md dizendo quando ler." ;;
  esac
done < <(find . -name '*.md' ! -name INDEX.md ! -path './.obsidian/*' | sed 's#^\./##' | sort)

# O índice só pode citar nota que existe.
while IFS= read -r nota; do
  [ -f "$nota" ] || erro "INDEX.md: cita $nota, que não existe."
done < <(sed -nE 's/^- ([^ ]+\.md) .*/\1/p' INDEX.md)

# [[pasta/nota]], [[nota]], [[nota|texto]] e [[nota#seção]] precisam apontar para uma nota.
while IFS=: read -r origem link; do
  alvo=${link#\[\[}; alvo=${alvo%\]\]}; alvo=${alvo%%|*}; alvo=${alvo%%#*}; alvo=${alvo%.md}
  [ -z "$alvo" ] && continue
  [ -f "$alvo.md" ] || [ -n "$(find . -name "$(basename "$alvo").md" -print -quit)" ] ||
    erro "${origem#./}: o link [[${alvo}]] não leva a nenhuma nota."
done < <(grep -roE --include='*.md' '\[\[[^]]+\]\]' . || true)

[ $erros -eq 0 ] && echo "Memória ok."
exit $erros
