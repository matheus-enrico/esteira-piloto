# Java (Spring Boot)

## Comandos, de dentro da pasta da parte
- Um teste só: `mvn -q test -Dtest=<Classe>#<método>`
- Dependência nova: no `pom.xml`, sem versão quando o Spring Boot já define.

## Onde fica cada coisa
Pacote base: `com.maenrico.app`.

| Pacote | Conteúdo | Pode chamar |
|---|---|---|
| `controller` | rotas HTTP, `dto/` | `service`, `model` |
| `service` | regras de negócio | `repository`, `client`, `model` |
| `repository` | acesso ao banco | `model` |
| `client` | chamadas a serviços externos | `model` |
| `model` | entidades e exceções do domínio | nada |
| `config` | beans e propriedades | tudo |

`ArquiteturaTests` confere esta tabela, e o build falha se ela for quebrada.

## Padrões
- Injeção pelo construtor, campos `private final`. Nada de `@Autowired` em campo, a não ser em teste.
- Controller recebe e devolve DTO (`record`), nunca a entidade.
- Validação de entrada com Bean Validation no DTO; regra de negócio no Service.
- Erros viram resposta HTTP num `@RestControllerAdvice`, no formato `ProblemDetail`.

## Testes
- Pela rota, com a aplicação inteira: `@SpringBootTest` e `MockMvc`.
- Teste de unidade no Service só para regra com muitos casos.
