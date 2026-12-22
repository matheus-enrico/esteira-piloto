# #41 — Banco fora do ar responde 503 e a aplicação volta sozinha

**Feito.** `bancoteste.Intermediario` fica entre a aplicação e o banco do teste e encaminha, recusa, não responde ou corta a conexão ao ver um texto (`CortaAoVer`). `bancoteste.MigracoesComTrava` segura a migração para provar a barreira `pronto`. Os testes pela rota estão em `rotas/banco_fora_test.go`: banco travado dá 503 em cerca de 2,5 s, volta a 201 sem reiniciar, e COMMIT cortado dá 503 com o retry da mesma `Chave-Pedido` devolvendo a reserva gravada. Também fechou dois pontos da #39: `GET /saude` dá 503 `{"situacao":"iniciando"}` antes das migrações (`rotas.Banco` ganhou `Pronto()`), e `Migrar()` traduz o erro do goose.

**Voltas ao DEV: 0.** A TRIAGEM apontou `POST /reservas` sem conferir `Pronto()`, mas `NaTravaDaPessoa` já confere: não se confirmou. A QA acrescentou testes de `Migrar` sem nome de arquivo nem endereço no erro.

**CLIENTE:** foi sem isolamento (o `cliente` ficou sem cota) e derrubou o `esteira-postgres`. Ver [[licoes/2026-12-cliente-derruba-o-banco-comum]].

**Sugestões que ficaram:** para a #44, `/saude` com erro responde `situacao` e não `erro` (REVIEW, SEC). Nos testes, a barreira espera 1,2 s fixos e `deveCortar` só olha uma leitura por vez (REVIEW): só podem deixar o teste instável.
