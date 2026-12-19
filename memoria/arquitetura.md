# Arquitetura

Um módulo Spring Boot, dividido em camadas. Pacote base: `com.maenrico.esteirapiloto`.

| Pacote | Conteúdo | Pode chamar |
|---|---|---|
| `controller` | rotas HTTP, `dto/` | `service`, `model` |
| `service` | regras de negócio | `repository`, `client`, `model` |
| `repository` | acesso ao banco | `model` |
| `client` | chamadas a serviços externos | `model` |
| `model` | entidades e exceções do domínio | nada |
| `config` | beans e propriedades | tudo |

Controller não chama repository direto. `ArquiteturaTests` confere esta tabela, e o build falha se ela for quebrada.
