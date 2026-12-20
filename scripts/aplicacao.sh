#!/usr/bin/env bash
# Sobe o projeto inteiro da branch atual, para alguém usá-lo de fora (CLIENTE ou o dono).
# Uso: scripts/aplicacao.sh subir | reiniciar | parar     DESLOCA=1000 soma 1000 às portas de partes.json
# Cada parte recebe o endereço das outras (URL_API, URL_WEB...) e, se usar banco, um vazio. O reiniciar
# guarda os dados: serve para ver se eles continuam lá depois de a aplicação cair e voltar.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/partes.sh"
cd "$(git rev-parse --show-toplevel)"
DESLOCA=${DESLOCA:-0}
estado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/aplicacao-$DESLOCA"

parar() {
  local arquivo pid
  for arquivo in "$estado"/*.pid; do
    [ -f "$arquivo" ] || continue
    pid=$(<"$arquivo")
    # O pid é também o do grupo, por causa do setsid: cai a parte inteira, e só ela.
    if [[ "$(ps -o args= -p "$pid" 2>/dev/null)" == *esteira-parte* ]]; then
      kill -- "-$pid" 2>/dev/null || true
      for _ in {1..20}; do pgrep -g "$pid" >/dev/null || break; sleep 0.5; done
    fi
    rm -f "$arquivo"
  done
}

subir() {
  mkdir -p "$estado"
  parar
  local pasta linguagem porta pid nome
  while IFS=$'\t' read -r pasta _ porta; do
    [ -n "$porta" ] || continue # aplicativo não sobe num endereço
    nome=$(tr '[:lower:]-' '[:upper:]_' <<< "$pasta")
    export "URL_$nome=http://localhost:$((porta + DESLOCA))"
  done < <(partes)
  while IFS=$'\t' read -r pasta linguagem porta; do
    [ -n "$porta" ] || continue
    porta=$((porta + DESLOCA))
    ! curl -s --noproxy '*' -o /dev/null -m 2 "http://localhost:$porta/" || { echo "A porta $porta já está em uso." >&2; parar; return 1; }
    passo "$pasta: baixar dependências" na_parte "$pasta" "$linguagem" preparar < /dev/null || { parar; return 1; }
    passo "$pasta: montar" na_parte "$pasta" "$linguagem" construir < /dev/null || { parar; return 1; }
    [ -n "${MANTEM:-}" ] || passo "$pasta: banco de dados" bancos_vazios "app$DESLOCA" "$pasta" < /dev/null || { parar; return 1; }
    passo "$pasta: migrações" com_bancos "app$DESLOCA" "$pasta" na_parte "$pasta" "$linguagem" migrar < /dev/null || { parar; return 1; }
    # shellcheck disable=SC2016 # expande no bash de dentro
    { enderecos "app$DESLOCA" "$pasta"; exec setsid bash -c 'source "$1/partes.sh"; na_parte "$2" "$3" subir "$4"; exit' esteira-parte \
      "$ESTEIRA_SCRIPTS" "$pasta" "$linguagem" "$porta"; } > "$estado/$pasta.log" 2>&1 < /dev/null &
    pid=$!
    echo "$pid" > "$estado/$pasta.pid"
    for _ in {1..60}; do
      # Qualquer resposta HTTP serve, até 404: quer dizer que está no ar.
      if curl -s --noproxy '*' -o /dev/null -m 2 "http://localhost:$porta/"; then
        echo "$pasta no ar em http://localhost:$porta (log em $estado/$pasta.log)"
        continue 2
      fi
      kill -0 "$pid" 2>/dev/null || break
      sleep 1
    done
    echo "$pasta não subiu:" >&2
    tail -20 "$estado/$pasta.log" >&2
    parar
    return 1
  done < <(partes)
}

case ${1:-} in
  subir | parar) "$1" ;;
  reiniciar) MANTEM=1 subir ;;
  *) echo "Uso: scripts/aplicacao.sh subir | reiniciar | parar"; exit 1 ;;
esac
