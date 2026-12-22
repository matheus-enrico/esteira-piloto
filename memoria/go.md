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
- Corpo de pedido tem tamanho máximo: `io.ReadAll(http.MaxBytesReader(...))` e depois `json.Unmarshal`. Nunca `json.NewDecoder` direto no corpo: ver [[licoes/2026-12-json-decoder-nao-le-o-corpo-todo]].

## Testes
- Pela rota, com `httptest`. Casos parecidos viram tabela, com `t.Run`.

## Contrato
Esta parte chama outra do projeto? O endereço vem em `URL_<PASTA>`, por exemplo `URL_ESTOQUE`. Nos testes comuns, use uma imitação dela. E escreva um teste que fale com a de verdade, em `contrato_test.go`, com nome começado por `TestContrato`: chame o mesmo código que a aplicação usa e confira cada campo que ela lê.

Ele só roda com o projeto inteiro no ar, por `scripts/contrato.sh`, que o `scripts/verificar.sh` já chama. O banco da outra parte começa vazio: crie pela rota dela o que for consultar.
