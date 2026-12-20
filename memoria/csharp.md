# C# (ASP.NET Core)

## Comandos, de dentro da pasta da parte
- Um teste só: `dotnet test --filter-method "*NomeDoTeste"`
- Formatar: `dotnet format`
- Dependência nova: `dotnet add App package <nome>`. O `packages.lock.json` vai junto no commit.

## Onde fica cada coisa
| Pasta | Conteúdo | Pode chamar |
|---|---|---|
| `App/Program.cs` | configura a aplicação e registra as rotas | tudo |
| `App/Rotas/` | rotas HTTP e os tipos de entrada e saída | `Servicos` |
| `App/Servicos/` | regras de negócio; não conhece HTTP | `Dados`, `Modelos` |
| `App/Dados/` | banco e serviços externos | `Modelos` |
| `App/Modelos/` | entidades e exceções do domínio | nada |
| `Testes/` | testes | `App` |

## Padrões
- Aviso do compilador é erro. Não silencie: corrija.
- Entrada e saída são `record`, nunca a entidade.
- Erros viram `ProblemDetails`, num só lugar.
- Tudo que espera é `async`, e recebe o `CancellationToken`.

## Testes
- Pela rota, com `WebApplicationFactory`. Teste de unidade em `Servicos` só para regra com muitos casos.
