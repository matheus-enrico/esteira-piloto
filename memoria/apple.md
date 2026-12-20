# Aplicativo para iPhone e Mac (Swift e SwiftUI)

## Comandos
Todos pela raiz do projeto, com `scripts/rodar.sh <pasta>` na frente.

- Um teste só, em segundos: `swift test --package-path Nucleo --filter <nome>`
- Formatar: `swift format --in-place --recursive App Nucleo TestesDeTela`

Esta microVM é Linux e não compila tela. `scripts/mac.sh <pasta>` manda o código para o GitHub e traz erros e fotos: em 3 minutos se falhar no Mac, em uns 8 se estiver tudo certo. Use o tempo limite de 10 minutos e, se ele acabar, chame de novo, que a espera continua. O `scripts/verificar.sh` já o chama no fim. Para gastar poucas idas, deixe a regra pronta no `Nucleo` antes e junte as mudanças de tela.

## Onde fica cada coisa
| Pasta | Conteúdo | Pode chamar |
|---|---|---|
| `App/` | telas em SwiftUI, uma por arquivo, e o que é próprio da Apple (guardar dados, notificação) | `Nucleo` |
| `Nucleo/Sources/` | regras, cálculos, validação e o estado das telas; nada de SwiftUI nem UIKit | nada |
| `Nucleo/Tests/` | testes das regras | `Nucleo` |
| `TestesDeTela/` | testes que usam o aplicativo como uma pessoa, no iPhone e no Mac | o aplicativo |

Arquivo novo entra no projeto sozinho: não mexa em `App.xcodeproj`, salvo para a rede (abaixo). Dependência nova vai em `Nucleo/Package.swift`.

## Padrões
- Use só o que existe no iOS 26 e no macOS 26: o iPhone é testado com o Xcode 26, que não conhece novidade do 27.
- O mesmo código serve iPhone, iPad e Mac. Diferença pequena com `#if os(macOS)`; tela diferente, arquivo diferente.
- O estado da tela é uma classe `@MainActor @Observable` no `Nucleo`, que recebe pelo construtor quem guarda os dados (um `protocol`).
- Dados no aparelho: SwiftData. Tudo que é `@Model` fica em `App/Dados/`, que só importa Foundation, SwiftData e `Nucleo`, junto com `enum Dados`, que tem `static func abrir(_ configuracao: ModelConfiguration) throws -> ModelContainer` e, dentro de `#if DEBUG`, `static func exemplo(_ contexto: ModelContext)`, que insere um de cada modelo, todo preenchido.
- Quem já usa o aplicativo não pode perder o que guardou. Nasça com um `VersionedSchema` e um `SchemaMigrationPlan`. Campo novo é opcional ou tem valor padrão; mudança maior é versão nova do esquema, com migração. A esteira guarda o `exemplo` com a versão da `main` e abre com a sua.
- Senha e chave: Keychain. Se `UserDefaults.standard.string(forKey: "teste")` vier preenchido, guarde tudo em `URL.temporaryDirectory`, num arquivo com esse nome: cada teste de tela manda o seu.
- Fala com um servidor? O endereço vem de `UserDefaults.standard.string(forKey: "URL_<PASTA DELE>")` e, se não vier, é o de produção. Com `teste` preenchido não há servidor: use uma versão de mentira do `protocol`. Quem faz os pedidos fica no `Nucleo`, e `ContratoTests.swift` prova cada um contra o servidor de verdade, que o `scripts/verificar.sh` sobe: pegue o endereço em `ProcessInfo.processInfo.environment["URL_<PASTA DELE>"]` e use `.enabled(if:)` para pular o teste quando ele não vier. Sem `ENABLE_OUTGOING_NETWORK_CONNECTIONS = YES;` ao lado de cada `ENABLE_APP_SANDBOX = YES;` de `App.xcodeproj/project.pbxproj`, o Mac barra a rede e diz que não achou o servidor.
- Texto, botão e espaçamento do sistema: funcionam sozinhos com letra grande, modo escuro e leitor de tela. Ícone sem texto leva `accessibilityLabel`.
- Nada de `!`, `try!` nem `as!`.

## Testes
- Regra nova: teste no `Nucleo`, com Swift Testing.
- Jeito novo de usar a tela: teste em `TestesDeTela/`, filho de `TesteDeTela`. Roda no Mac. Os dados precisam continuar lá depois de fechar? No mesmo teste, chame `abrir()` de novo e confira.
- `Passeio.swift` é um teste só, que usa o aplicativo do começo ao fim e roda também no iPhone. Cresce a cada tarefa: `fotografar("nome do momento")` em cada estado (vazio, preenchido, erro) e `conferirAcessibilidade()` em cada tela. O CLIENTE julga por essas fotos.
- Ache os elementos pelo que a pessoa lê: `texto("...")`, `app.buttons["..."]`. Se não der, por `accessibilityIdentifier`.
- Use `tocar(...)` e `escrever("...", em: ...)`, de `TesteDeTela`: servem para iPhone e Mac e esperam o aparelho lento.
