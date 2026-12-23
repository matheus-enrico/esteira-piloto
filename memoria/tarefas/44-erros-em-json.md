# #44 — Todo erro em JSON, corpo grande recusado e nada de SQL no erro

**Feito.** `rotas/casca.go` envolve o `ServeMux`: quando nenhum padrão casa, grava a resposta do mux e transforma 404 e 405 em JSON (`{"erro": ...}`), com o `Allow` no 405; redirecionamento (`//`) passa como veio. GET e DELETE com corpo acima de 4 KB dão 413, sempre depois de conferir o `X-Pessoa` (sem ele, 401 primeiro); até 4 KB o corpo é ignorado. `/saude` com 503 traz `erro` e mantém `situacao`. Texto inválido em todas as rotas, erro forçado sem SQL e `/saude` sem `X-Pessoa` já tinham teste (`falhas_test.go`); a QA reforçou em `rotas/erros_test.go` e criou o roteiro `erros-em-json.sh`.

**Voltas ao DEV: 1.** O CLIENTE reprovou: `sala` ausente, `null` ou `""` em `POST /reservas` dava 404 "sala não encontrada", enquanto os outros tipos errados davam 422. O REVIEW já tinha apontado como sugestão. Agora `sala`, `inicio` e `fim` ausentes, nulos ou vazios dão 422 dizendo o campo, antes de olhar o banco ([[licoes/2026-12-sugestao-que-e-criterio]]).

**Mutações:** os 2 sobreviventes em `casca.go` são o `WriteHeader(200)` de reserva do gravador e o log de falha ao repetir a resposta; o mux sempre escreve o código, então não mudam o que se vê.

**TRIAGEM** não apontou nada. QA, REVIEW, SEC e CLIENTE (com isolamento) aprovaram na 2ª passada, todos com o programa principal.
