# Ruby (Rails, só API)

## Comandos, de dentro da pasta da parte
- Um teste só: `BUNDLE_PATH=vendor/bundle bundle exec rails test test/integration/x_test.rb -n "/nome/"`
- Formatar: `BUNDLE_PATH=vendor/bundle bundle exec rubocop -a`
- Dependência nova: no `Gemfile`, e depois `BUNDLE_PATH=vendor/bundle bundle lock`.

O projeto começa sem banco. Se o SPEC pedir um, a primeira issue liga o Active Record.

## Onde fica cada coisa
| Pasta | Conteúdo | Pode chamar |
|---|---|---|
| `app/controllers/` | recebe o pedido e devolve a resposta | `services`, `models` |
| `app/services/` | regras de negócio; não conhece HTTP | `models` |
| `app/models/` | entidades e acesso ao banco | nada |

## Padrões
- Controller curto: filtra os parâmetros com `params.expect`, chama um service e responde.
- Erros viram resposta HTTP com `rescue_from`, no `ApplicationController`.
- Consulta nunca junta texto do usuário: use `where(nome: valor)`.

## Testes
- Pela rota, com `ActionDispatch::IntegrationTest`. Teste de unidade em `services` só para regra com muitos casos.
