# Java (Spring Boot)

## Comandos
Todos pela raiz do projeto, com `scripts/rodar.sh <pasta>` na frente, que já liga o banco e o ambiente.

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

## Contrato
Esta parte chama outra do projeto? O endereço vem em `URL_<PASTA>`, por exemplo `URL_ESTOQUE`. Nos testes comuns, use uma imitação dela. E escreva um teste que fale com a de verdade, numa classe com nome terminado em `ContratoTests`: chame o mesmo código que a aplicação usa e confira cada campo que ela lê.

Ele só roda com o projeto inteiro no ar, por `scripts/contrato.sh`, que o `scripts/verificar.sh` já chama. O banco da outra parte começa vazio: crie pela rota dela o que for consultar.
