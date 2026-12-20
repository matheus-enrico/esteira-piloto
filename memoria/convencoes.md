# Convenções

## Nomes
- Domínio em português (`Usuario`, `salvar`, `buscarPorId`); termos do Spring em inglês (`Controller`, `Service`, `Repository`).
- Classes no singular: `ClienteController`, `ClienteService`. Rotas no plural: `/clientes`.

## Código
- Injeção pelo construtor, campos `private final`. Nada de `@Autowired` em campo.
- Controller recebe e devolve DTO (`record`), nunca a entidade.
- Validação de entrada com Bean Validation no DTO; regra de negócio no Service.
- Erros viram resposta HTTP num `@RestControllerAdvice`, no formato `ProblemDetail`.

- Comentário conta o porquê que o código não mostra: uma decisão, um limite externo, um caso estranho. Fica ao lado do código, curto. Nunca repete o que a linha já diz.
- Arquivo com mais de 400 linhas não pode crescer: separe a responsabilidade nova em outra classe.

## Testes
- Nome diz o comportamento: `devolve409QuandoEmailJaExiste`.
- Todo critério de aceite da issue tem pelo menos um teste.
- Teste pela rota, com a aplicação inteira (`@SpringBootTest` e `MockMvc`). Teste de unidade no Service só para regra com muitos casos.
