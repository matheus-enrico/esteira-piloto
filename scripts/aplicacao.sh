#!/usr/bin/env bash
# Sobe a aplicação da branch atual, para alguém usá-la de fora (CLIENTE ou o dono do projeto).
# Uso: scripts/aplicacao.sh subir | parar     PORTA=8080 por padrão
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
PORTA=${PORTA:-8080}
estado="${XDG_CACHE_HOME:-$HOME/.cache}/esteira/aplicacao-$PORTA"

parar() {
  [ -f "$estado.pid" ] || return 0
  local pid
  pid=$(<"$estado.pid")
  if [[ "$(ps -o args= -p "$pid" 2>/dev/null)" == *"server.port=$PORTA"* ]]; then
    kill "$pid"
    for _ in {1..20}; do kill -0 "$pid" 2>/dev/null || break; sleep 0.5; done
  fi
  rm -f "$estado.pid"
}

subir() {
  mkdir -p "$(dirname "$estado")"
  parar
  ./mvnw -q -DskipTests package
  local jar
  jar=$(find target -maxdepth 1 -name '*.jar' ! -name '*-plain.jar' | head -1)
  cp "$jar" "$estado.jar" # uma cópia: o próximo build não derruba a que está no ar
  nohup java -jar "$estado.jar" "--server.port=$PORTA" > "$estado.log" 2>&1 < /dev/null &
  echo $! > "$estado.pid"
  for _ in {1..60}; do
    # Qualquer resposta HTTP serve, até 404: quer dizer que está no ar.
    if curl -s --noproxy '*' -o /dev/null -m 2 "http://localhost:$PORTA/"; then
      echo "No ar em http://localhost:$PORTA (log em $estado.log)"
      return 0
    fi
    kill -0 "$(<"$estado.pid")" 2>/dev/null || break
    sleep 1
  done
  echo "A aplicação não subiu:" >&2
  tail -20 "$estado.log" >&2
  return 1
}

case ${1:-} in
  subir | parar) "$1" ;;
  *) echo "Uso: scripts/aplicacao.sh subir | parar"; exit 1 ;;
esac
