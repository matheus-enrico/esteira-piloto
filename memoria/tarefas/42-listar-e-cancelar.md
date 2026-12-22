# #42 — Ver as próprias reservas e cancelar uma delas

**Feito.** `GET /reservas` lista só as reservas futuras de quem pede, em ordem crescente de início, e devolve `[]` sem nenhuma. `DELETE /reservas/{id}` segue a "Cancelar" da arquitetura: `DELETE ... WHERE id AND pessoa AND lower(periodo) > agora`; zero linhas → 409 se a reserva é da pessoa e já começou, senão 404. Id que não é uuid dá o mesmo 404 sem ir ao banco. Código em `negocio/cancelar.go`, `dados/minhas.go` e `rotas/cancelar.go`; `Repositorio` ganhou três métodos e há `negocio.ErrJaComecou`.
O teste de `Chave-Pedido` depois de cancelar agora cancela pela rota (antes apagava direto no banco) e confere que a chave devolve a reserva original sem criar outra.

**Voltas ao DEV: 0.** TRIAGEM, QA, REVIEW, SEC e CLIENTE aprovaram de primeira. A QA acrescentou `rotas/cancelar_bordas_test.go` (início exato, horário de verão, `DELETE`s simultâneos, limite de 3 depois de cancelar) e os roteiros `listar-reservas.sh` e `cancelar-reserva.sh`.

**CLIENTE:** o comando `cliente` saiu com 4, sem parecer (não era cota). Foi recrutado com `claude`, sem isolamento, com o aviso de [[licoes/2026-12-cliente-derruba-o-banco-comum]]. Não conferiu o 409 (precisa de relógio): fica com o teste.

**Sugestões que ficaram:** desempate `ORDER BY lower(periodo), id` na lista (REVIEW); limite de 4 KB no corpo também em `GET` e `DELETE`, que hoje ignoram o corpo (SEC), cabe na #44.
