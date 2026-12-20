#!/usr/bin/env bash
# Regras de código, testes e cobertura mínima, em cada parte do projeto.
# Uso: scripts/verificar.sh [pasta]     sem pasta, confere todas
set -uo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)" || exit 1

MINIMO=8000 # 80% das linhas, combinado na seção 8 do SPEC
erros=0 vistas=0

while IFS=$'\t' read -r pasta linguagem _; do
  [ -z "${1:-}" ] || [ "$1" = "$pasta" ] || continue
  vistas=$((vistas + 1))
  inicio=$SECONDS
  passo "$pasta: baixar dependências" na_parte "$pasta" "$linguagem" preparar < /dev/null || { erros=1; continue; }
  passo "$pasta: regras e testes" na_parte "$pasta" "$linguagem" verificar < /dev/null || { erros=1; continue; }
  total=$(na_parte "$pasta" "$linguagem" cobertura)
  if ! [[ $total =~ ^[0-9]+$ ]]; then
    echo "FALHOU: $pasta: não consegui medir a cobertura. Algum teste rodou?"; erros=1; continue
  fi
  printf '%s (%s): testes ok, cobertura de %d,%02d%%, %ds\n' "$pasta" "$linguagem" $((total / 100)) $((total % 100)) $((SECONDS - inicio))
  if [ "$total" -lt $MINIMO ]; then
    echo "FALHOU: $pasta: a cobertura mínima é $((MINIMO / 100))%."; erros=1
  fi
done < <(partes)

if [ $vistas -eq 0 ]; then
  [ -z "${1:-}" ] || { echo "Não existe a parte $1 em partes.json."; exit 1; }
  echo "O projeto ainda não tem código: partes.json está vazio."
fi
exit $erros
