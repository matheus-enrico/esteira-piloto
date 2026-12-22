# shellcheck shell=bash disable=SC2034
# Go, só com a biblioteca padrão. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="go@1.27.5 golangci-lint@2.16.0"
FONTES='\.go$'
TESTES='(_test\.go$|/bancoteste/)'
CONTRATO='contrato_test\.go$'
EVALS='evals_test\.go$'
CPD=go
TRAVA=go.mod
PROTEGIDOS=".golangci.yml"
FRONTEIRAS='
/internal/negocio/ => "(app/internal/(rotas|dados)|net/http|database/sql) => A regra de negócio não conhece HTTP nem banco: declare aqui a interface do que precisa, e deixe internal/dados implementar.
/internal/dados/ => "app/internal/rotas => O banco não chama as rotas: devolva o valor ou o erro, e quem chamou decide.
/internal/rotas/ => "app/internal/dados => A rota não fala com o banco: chame o serviço de internal/negocio.
'
export GOTOOLCHAIN=local GOFLAGS=-mod=readonly
preparar() { go mod download; }
# O MySQL em Go usa outro formato de endereço.
ambiente() {
  [[ ${DATABASE_URL:-} != mysql://* ]] || DATABASE_URL=$(sed -E 's#^mysql://([^@]+)@([^/]+)/(.*)$#\1@tcp(\2)/\3?parseTime=true\&multiStatements=true#' <<< "$DATABASE_URL")
}
# O main.go só liga o servidor, e o bancoteste só serve aos testes: ficam fora da conta.
verificar() {
  golangci-lint run ./... && go vet ./... && go test -race -skip '^Test(Contrato|Evals)' -coverpkg=./... -coverprofile=.cobertura.bruta ./... &&
    grep -vE '^[^ ]*/(main\.go|bancoteste/[^ ]*):' .cobertura.bruta > .cobertura
}
testar() { go test -count=1 -skip '^Test(Contrato|Evals)' ./...; }
compila() { go build ./...; }
contrato() { go test -count=1 -run '^TestContrato' ./...; }
evals() { go test -count=1 -timeout 60m -run '^TestEvals' ./...; }
cobertura() { go tool cover -func=.cobertura | awk '/^total:/ { sub("%", "", $NF); printf "%d\n", $NF * 100 }'; }
construir() { go build -o .montado/app.novo . && mv .montado/app.novo .montado/app; }
subir() { PORT="$1" .montado/app; }
