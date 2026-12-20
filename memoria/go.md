# Go

## Comandos
Todos pela raiz do projeto, com `scripts/rodar.sh <pasta>` na frente, que já liga o banco e o ambiente.

- Um teste só: `go test ./internal/rotas -run 'TestNome$'`
- Formatar: `golangci-lint fmt`
- Dependência nova: `env GOFLAGS=-mod=mod go get <módulo>` e `go mod tidy`. Prefira a biblioteca padrão.

## Onde fica cada coisa
| Pasta | Conteúdo | Pode chamar |
|---|---|---|
| `main.go` | lê a configuração, liga as partes e sobe o servidor | tudo |
| `internal/rotas/` | rotas HTTP | `negocio` |
| `internal/negocio/` | regras e tipos do domínio; não conhece HTTP nem banco | nada |
| `internal/dados/` | banco e serviços externos | `negocio` |

Quem usa define a interface: `negocio` diz do que precisa, `dados` implementa.

## Padrões
- Erro se devolve com contexto: `fmt.Errorf("salvar usuário: %w", err)`. `panic` só para erro de programação.
- `context.Context` é o primeiro parâmetro do que faz rede ou banco.
- Corpo de pedido tem tamanho máximo: `http.MaxBytesReader`.

## Testes
- Pela rota, com `httptest`. Casos parecidos viram tabela, com `t.Run`.
