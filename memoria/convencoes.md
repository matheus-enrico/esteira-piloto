# Convenções

## Nomes
- Domínio em português (`Usuario`, `salvar`, `buscarPorId`); termos do Spring em inglês (`Controller`, `Service`, `Repository`).
- Classes no singular: `ClienteController`, `ClienteService`. Rotas no plural: `/clientes`.

## Código
- Injeção pelo construtor, campos `private final`. Nada de `@Autowired` em campo.
- Controller recebe e devolve DTO (`record`), nunca a entidade.
- Validação de entrada com Bean Validation no DTO; regra de negócio no Service.
- Erros viram resposta HTTP num `@RestControllerAdvice`, no formato `ProblemDetail`.

## Testes
- Nome diz o comportamento: `devolve409QuandoEmailJaExiste`.
- Todo critério de aceite da issue tem pelo menos um teste.
- Service com teste de unidade; Controller com `@WebMvcTest`.
