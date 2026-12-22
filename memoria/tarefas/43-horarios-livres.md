# #43 — Ver os horários livres de uma sala num dia

**Feito.** `GET /salas/{sala}/livres?dia=AAAA-MM-DD` devolve os intervalos livres entre 07:00 e 22:00 de Nova York, em ordem, juntando os vizinhos, só com `inicio` e `fim`. Código em `negocio/livres.go`, `dados/livres.go` e `rotas/livres.go`; o `Repositorio` ganhou `ReservasDaSala`, que parte da tabela `salas` com `LEFT JOIN` (sala inexistente dá 404 mesmo sem reservas, ponto do CRITICO). Sala fora de `^[a-z]{1,20}$` dá 404 sem ir ao banco; dia fora do formato, 422. Sem trava e sem migração nova: usa o índice do `EXCLUDE`.

**Voltas ao DEV: 0.** O DEV mandou o plano antes (rota, contrato e consulta) e recebeu ok. TRIAGEM, QA, REVIEW, SEC e CLIENTE aprovaram de primeira. A QA acrescentou `rotas/livres_bordas_test.go` (dia cheio, troca de horário, bissexto, `dia` vazio e `%ff`, 503) e o roteiro `horarios-livres.sh`.

**Desempenho:** 50 mil reservas e 20 simultâneos, p95 entre 2 e 7 ms no teste Go (limite 150 ms). O CLIENTE e o roteiro não conseguem gravar 50 mil pela API (90 dias × 3 salas cabem 16.200 horários): esse volume fica só com o teste.

**Mutações:** os 2 sobreviventes em `dados/livres.go` trocam `existe` para `true` junto com erro; são equivalentes, porque o chamador ignora `existe` quando há erro.

**Sugestões que ficaram:** `dia` repetido na query usa o primeiro (REVIEW e SEC); conferir `X-Pessoa` antes de ler a query (SEC). 404/405 em texto puro seguem para a #44.
