# Python (FastAPI)

## Comandos, de dentro da pasta da parte
- Um teste só: `uv run pytest testes/test_x.py::test_nome -q`
- Formatar: `uv run ruff format .`
- Dependência nova: `uv add <pacote>`. Pacote com menos de 7 dias é recusado de propósito.

## Onde fica cada coisa
| Lugar | Conteúdo | Pode chamar |
|---|---|---|
| `app/main.py` | cria a aplicação e inclui as rotas | `rotas` |
| `app/rotas/` | rotas HTTP e modelos de entrada e saída | `servicos` |
| `app/servicos/` | regras de negócio; não conhece HTTP | `dados`, `modelos` |
| `app/dados/` | banco e serviços externos | `modelos` |
| `app/modelos/` | entidades e exceções do domínio | nada |

## Padrões
- Tudo com tipo: o mypy roda no modo estrito.
- Entrada e saída das rotas são modelos do Pydantic, nunca a entidade.
- Erro de negócio é exceção própria, transformada em resposta HTTP num só lugar, no `main.py`.

## Testes
- Pela rota, com `TestClient`. Teste de unidade em `servicos/` só para regra com muitos casos.
