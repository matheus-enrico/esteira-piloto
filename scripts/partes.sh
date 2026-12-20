# shellcheck shell=bash
# Carregado pelos outros scripts. Lê partes.json, que diz de que o projeto é feito:
#   [{"pasta": "web", "linguagem": "nextjs", "porta": 3000},
#    {"pasta": "api", "linguagem": "go", "porta": 8080, "usa": ["postgres"]}]
# O que muda de uma linguagem para outra fica em scripts/linguagens/<linguagem>.sh:
#   FERRAMENTAS  o que instalar (mise), com versão        FONTES, TESTES  quais arquivos são de cada tipo
#   TRAVA        o arquivo com as dependências exatas     CPD             o nome da linguagem no PMD CPD
#   PROTEGIDOS   regras que um agente não pode afrouxar
#   preparar     baixa as dependências                    verificar       regras de código e testes
#   cobertura    em centésimos de ponto: 8750 é 87,5%     construir       monta para rodar
#   subir        roda na porta $1, sem soltar o terminal  inventario      (opcional) gera a TRAVA
#   migrar       (opcional) cria as tabelas no banco      ambiente        (opcional) passa DATABASE_URL para o jeito da linguagem
#   telas        (opcional) o que só um Mac compila       PACOTES         (opcional) o que instalar do sistema (apt)
#   contrato     (opcional) testes contra as outras partes de verdade, no ar
#   batizar      (opcional) dá nome e identidade ao código inicial, quando a parte nasce
# Aplicativo ("apple") não tem porta, porque não sobe num endereço, e tem "nome", o que aparece embaixo do ícone.
ESTEIRA_SCRIPTS=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
export ESTEIRA_SCRIPTS
# shellcheck source=/dev/null
source "$ESTEIRA_SCRIPTS/servicos.sh"

partes() { jq -r '.[] | [.pasta, .linguagem, .porta] | @tsv' "${1:-partes.json}"; }

# na_parte <pasta> <linguagem> <comando...>: roda o comando dentro da pasta, com as funções da linguagem.
na_parte() (
  local pasta=$1 linguagem=$2
  shift 2
  inventario() { :; }
  migrar() { :; }
  telas() { :; }
  ambiente() { :; }
  tudo() { migrar && verificar; }
  # shellcheck source=/dev/null
  source "$ESTEIRA_SCRIPTS/linguagens/$linguagem.sh" || exit 1
  cd "$pasta" || exit 1
  ambiente
  "$@"
)
valor() { printf '%s' "${!1:-}"; } # na_parte web nextjs valor TRAVA

# passo <nome> <comando...>: só mostra a saída se der errado, para não encher a conversa dos agentes.
passo() {
  local nome=$1 log
  shift
  log=$(mktemp)
  if "$@" > "$log" 2>&1; then
    rm -f "$log"
  else
    echo "FALHOU: $nome"
    tail -n 60 "$log"
    rm -f "$log"
    return 1
  fi
}

# Os arquivos de código de uma parte, sem os de teste. Só o que está no git.
fontes() {
  local f t
  f=$(na_parte . "$2" valor FONTES) t=$(na_parte . "$2" valor TESTES)
  git ls-files -- "$1" | { grep -E "$f" || true; } | { grep -vE "$t" || true; }
}
