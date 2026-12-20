# shellcheck shell=bash
# Os bancos que as partes usam: "usa": ["postgres"] em partes.json. Carregado por partes.sh.
# Cada um roda num contêiner, na mesma versão na microVM e no porteiro. Só responde dentro da própria
# máquina e guarda tudo na memória: por isso não tem senha, e cada teste e cada subida começam do zero.
SERVICOS="postgres mysql mongodb redis"

imagem() {
  case $1 in
    postgres) echo postgres:18.7@sha256:5bf055c7e002b432aea71501b03b09c53097f68e4456a87529efb48637fae579 ;;
    mysql) echo mysql:9.7.4@sha256:2649e23cc0ddb47550b1d4159662390e43a2326a190ae40365479ef94bded9c0 ;;
    mongodb) echo mongo:8.0.40@sha256:409c6c0c62512e19f2b24460e17d5114ed147d555ef4b782d72c902cb816c81c ;;
    redis) echo redis:8.12.2@sha256:f0f308ce3b9a22a57e11df9e8d7fdfc48daf4351c3ca3d2c017a2fb0e9df071a ;;
    *) echo "Serviço desconhecido: $1. Prontos: $SERVICOS" >&2; return 1 ;;
  esac
}

# Sem esperar o disco: se a máquina cair, perde-se só banco de teste.
cria_servico() {
  local imagem roda=(docker run -d --name "esteira-$1" --restart unless-stopped)
  imagem=$(imagem "$1") || return 1
  case $1 in
    postgres) "${roda[@]}" -p 127.0.0.1:5432:5432 --tmpfs /var/lib/postgresql --shm-size 256m -e POSTGRES_HOST_AUTH_METHOD=trust \
      "$imagem" -c fsync=off -c synchronous_commit=off -c full_page_writes=off -c max_connections=200 ;;
    mysql) "${roda[@]}" -p 127.0.0.1:3306:3306 --tmpfs /var/lib/mysql -e MYSQL_ALLOW_EMPTY_PASSWORD=yes \
      "$imagem" --skip-log-bin --innodb-flush-log-at-trx-commit=0 --innodb-buffer-pool-size=64M --performance-schema=OFF ;;
    mongodb) "${roda[@]}" -p 127.0.0.1:27017:27017 --tmpfs /data/db "$imagem" --replSet esteira --wiredTigerCacheSizeGB 0.25 ;;
    redis) "${roda[@]}" -p 127.0.0.1:6379:6379 "$imagem" --save "" --appendonly no --databases 256 ;;
  esac
}

pronto() {
  case $1 in # pela rede: enquanto se prepara, o banco só responde por dentro
    postgres) docker exec esteira-postgres pg_isready -q -h 127.0.0.1 -U postgres ;;
    mysql) docker exec esteira-mysql mysqladmin ping -h 127.0.0.1 --silent ;;
    mongodb) # um conjunto de um servidor só, porque sem isso o MongoDB não tem transação
      docker exec esteira-mongodb mongosh --quiet --eval '
        try { rs.status() } catch { rs.initiate({_id: "esteira", members: [{_id: 0, host: "127.0.0.1:27017"}]}) }
        if (!db.hello().isWritablePrimary) quit(1)' ;;
    redis) docker exec esteira-redis redis-cli ping ;;
  esac >/dev/null 2>&1
}

esvazia() { # esvazia <serviço> <banco> <número, para o Redis>
  case $1 in
    postgres) docker exec esteira-postgres psql -q -h 127.0.0.1 -U postgres -v ON_ERROR_STOP=1 \
      -c "DROP DATABASE IF EXISTS $2 WITH (FORCE)" -c "CREATE DATABASE $2" ;;
    mysql) docker exec esteira-mysql mysql -h 127.0.0.1 -e "DROP DATABASE IF EXISTS $2; CREATE DATABASE $2" ;;
    mongodb) docker exec esteira-mongodb mongosh --quiet "$2" --eval 'db.dropDatabase()' ;;
    redis) docker exec esteira-redis redis-cli -n "$3" flushdb ;;
  esac
}

usa() { jq -r --arg p "$1" '.[] | select(.pasta == $p) | .usa // [] | .[]' partes.json; }

# Um banco por parte, por pasta do projeto e por uso ("teste", "app0"): ninguém pisa no banco do outro.
nome_do_banco() { echo "${2//-/_}_$1_$(cksum <<< "$PWD" | cut -d' ' -f1)"; }
numero_do_banco() { echo $(($(nome_do_banco "$1" "$2" | cksum | cut -d' ' -f1) % 256)); }

# bancos_vazios <uso> <pasta>: deixa no ar o que a parte usa, com um banco novo em cada um.
bancos_vazios() {
  local servico tentativa
  for servico in $(usa "$2"); do
    (
      flock 8 # duas conferências ao mesmo tempo não criam o mesmo contêiner
      if [ "$(docker inspect -f '{{.State.Running}} {{.Config.Image}}' "esteira-$servico" 2>/dev/null)" != "true $(imagem "$servico")" ]; then
        docker rm -f "esteira-$servico" >/dev/null 2>&1
        cria_servico "$servico" || exit 1
      fi
    ) 8> "${TMPDIR:-/tmp}/esteira-servicos.trava" || return 1
    for tentativa in {1..90}; do
      if pronto "$servico"; then break; fi
      [ "$tentativa" -lt 90 ] || { echo "O $servico não respondeu:"; docker logs --tail 20 "esteira-$servico"; return 1; }
      sleep 1
    done
    esvazia "$servico" "$(nome_do_banco "$1" "$2")" "$(numero_do_banco "$1" "$2")" || return 1
  done
}

# Os endereços vão para o ambiente de quem chamou. Fora da esteira, quem dá essas variáveis, com senha,
# é o lugar onde a aplicação for publicada.
enderecos() { # enderecos <uso> <pasta>
  local banco servico
  banco=$(nome_do_banco "$1" "$2")
  for servico in $(usa "$2"); do
    case $servico in
      postgres) export DATABASE_URL="postgresql://postgres@127.0.0.1:5432/$banco" ;;
      mysql) export DATABASE_URL="mysql://root@127.0.0.1:3306/$banco" ;;
      mongodb) export MONGODB_URL="mongodb://127.0.0.1:27017/$banco" ;;
      redis) REDIS_URL="redis://127.0.0.1:6379/$(numero_do_banco "$1" "$2")"; export REDIS_URL ;;
    esac
  done
}
com_bancos() ( enderecos "$1" "$2"; shift 2; "$@" ) # com_bancos <uso> <pasta> <comando...>
