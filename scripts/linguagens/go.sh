# shellcheck shell=bash disable=SC2034
# Go, só com a biblioteca padrão. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="go@1.27.5 golangci-lint@2.16.0"
FONTES='\.go$'
TESTES='_test\.go$'
CPD=go
TRAVA=go.mod
PROTEGIDOS=".golangci.yml"
export GOTOOLCHAIN=local GOFLAGS=-mod=readonly
preparar() { go mod download; }
# O main.go só liga o servidor: fica fora da conta.
verificar() {
  golangci-lint run ./... && go vet ./... && go test -coverpkg=./... -coverprofile=.cobertura.bruta ./... &&
    grep -vE '^[^ ]*/main\.go:' .cobertura.bruta > .cobertura
}
cobertura() { go tool cover -func=.cobertura | awk '/^total:/ { sub("%", "", $NF); printf "%d\n", $NF * 100 }'; }
construir() { go build -o .montado/app.novo . && mv .montado/app.novo .montado/app; }
subir() { PORT="$1" .montado/app; }
